package modelproxy_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/modelproxy"
)

const token = "the-subscription-token"

// anthropic stands in for api.anthropic.com: a TLS server on the host, which the proxy's container
// reaches. It records the requests it gets.
type anthropic struct {
	*httptest.Server
	addr string // host:port
	ca   string // the PEM file of the authority that signed its certificate

	mu  sync.Mutex
	got []*request
}

// request is a request as Anthropic gets it.
type request struct {
	*http.Request
	body string
}

func (a *anthropic) requests() []*request {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.got
}

// standIn starts a stand-in whose certificate is for name and which answers with handler.
func standIn(t *testing.T, name string, handler http.HandlerFunc) *anthropic {
	t.Helper()
	a := &anthropic{}
	ln, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	// Podman's name for the host. The host's own address doesn't do: with pasta, Podman's network
	// for rootless containers since 5.0, the container has that address itself.
	a.addr = net.JoinHostPort("host.containers.internal", port)
	a.Server = &httptest.Server{Listener: ln, Config: &http.Server{
		ErrorLog: log.New(io.Discard, "", 0), // a refused handshake is expected in some tests
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("%s %s: %v", r.Method, r.RequestURI, err)
			}
			a.mu.Lock()
			a.got = append(a.got, &request{r, string(body)})
			a.mu.Unlock()
			handler(w, r)
		}),
	}}
	cert, ca := certificate(t, name)
	a.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	a.StartTLS()
	t.Cleanup(a.Close)
	a.ca = filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(a.ca, ca, 0o644); err != nil {
		t.Fatal(err)
	}
	return a
}

// answer is a handler that answers with text.
func answer(text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, text) }
}

// certificate makes a certificate for name, signed by an authority of its own, whose certificate it
// gives as PEM.
func certificate(t *testing.T, name string) (cert tls.Certificate, ca []byte) {
	t.Helper()
	sign := func(template, parent *x509.Certificate, parentKey *ecdsa.PrivateKey) ([]byte, *ecdsa.PrivateKey) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if parentKey == nil {
			parentKey = key
		}
		template.NotBefore, template.NotAfter = time.Now().Add(-time.Hour), time.Now().Add(time.Hour)
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, parentKey)
		if err != nil {
			t.Fatal(err)
		}
		return der, key
	}
	authority := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test authority"},
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, caKey := sign(authority, authority, nil)
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: name}, DNSNames: []string{name},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, key := sign(leaf, authority, caKey)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key},
		pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
}

// needPodman skips the test where there is no rootless Podman, unless LOOM_CONTAINER_TESTS is set,
// as in ci, where it fails.
func needPodman(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("podman"); err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but there is no podman")
		}
		t.Skip("no podman")
	}
	var out bytes.Buffer
	if err := modelproxy.Pull(&out); err != nil {
		t.Fatalf("Pull: %v\n%s", err, out.String())
	}
}

// start starts the proxy in front of a, for the test's duration, and gives a client of it.
func start(t *testing.T, a *anthropic) *http.Client {
	t.Helper()
	needPodman(t)
	var out bytes.Buffer
	r, err := modelproxy.Proxy{Token: token, Address: a.addr, CA: a.ca}.Start(&out)
	if err != nil {
		t.Fatalf("Start: %v\n%s", err, out.String())
	}
	t.Cleanup(func() {
		if err := r.Stop(); err != nil {
			t.Errorf("Stop: %v", err)
		}
		if t.Failed() {
			t.Logf("the proxy's log:\n%s", out.String())
		}
	})
	return client(r)
}

// client gives a client whose every connection goes to the proxy's socket.
func client(r *modelproxy.Running) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DisableCompression: true,
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return new(net.Dialer).DialContext(ctx, "unix", r.Socket)
		},
	}}
}

// send sends a small request as the agent does, over plain HTTP, and gives the answer's status and
// body.
func send(t *testing.T, c *http.Client, method, path string, header http.Header) (int, string) {
	t.Helper()
	return sendBody(t, c, method, path, header, `{"model":"m"}`)
}

// sendBody is send with a body.
func sendBody(t *testing.T, c *http.Client, method, path string, header http.Header, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, "http://model.gateway/", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.URL.Opaque = path // sent as it is
	for name, values := range header {
		req.Header[name] = values
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(answer)
}

// Scenario: A messages endpoint (spec model-proxy).
func TestMessagesEndpoint(t *testing.T) {
	t.Parallel()
	a := standIn(t, "api.anthropic.com", answer("hello"))
	c := start(t, a)
	for i, path := range []string{"/v1/messages", "/v1/messages?beta=true", "/v1/messages/count_tokens", "/v1/messages/count_tokens?beta=true"} {
		if status, body := send(t, c, "POST", path, nil); status != 200 || body != "hello" {
			t.Fatalf("POST %s = %d %q, want Anthropic's answer", path, status, body)
		}
		got := a.requests()[i]
		if got.Method != "POST" || got.RequestURI != path || got.Host != "api.anthropic.com" {
			t.Errorf("POST %s reached Anthropic as %s %s at %s", path, got.Method, got.RequestURI, got.Host)
		}
		if auth := got.Header["Authorization"]; len(auth) != 1 || auth[0] != "Bearer "+token {
			t.Errorf("POST %s: Authorization = %q, want the subscription token", path, auth)
		}
	}
}

// Scenario: The proxy can't start (spec model-proxy): Envoy refuses its configuration.
func TestProxyCannotStart(t *testing.T) {
	t.Parallel()
	needPodman(t)
	var out bytes.Buffer
	r, err := modelproxy.Proxy{Token: token, Address: "api.anthropic.com:99999"}.Start(&out)
	if err == nil {
		r.Stop()
		t.Fatal("Start succeeded with an address that can't be")
	}
	if !strings.Contains(out.String(), "99999") {
		t.Errorf("the log lacks Envoy's reason:\n%s", out.String())
	}
}

// Scenario: Another endpoint (spec model-proxy).
func TestAnotherEndpoint(t *testing.T) {
	t.Parallel()
	a := standIn(t, "api.anthropic.com", answer("hello"))
	c := start(t, a)
	for _, request := range []string{
		"GET /v1/files", "GET /v1/messages", "POST /v1/messages/batches", "POST /", "POST /v1/messages/",
		"POST /v1/messages?beta=false", "POST /v1/messages?beta=true&x=1", "POST /v1/messages?x=1",
		"POST //v1/messages", "POST /v1//messages", "POST /v1%2Fmessages", "POST /v1/files/../messages",
		"POST /v1/messages/../files", "POST /V1/messages",
	} {
		method, path, _ := strings.Cut(request, " ")
		if status, body := send(t, c, method, path, nil); status != 403 || !strings.Contains(body, "Loom's model proxy") {
			t.Errorf("%s = %d %q, want it refused by Loom's model proxy", request, status, body)
		}
	}
	for _, got := range a.requests() {
		t.Errorf("Anthropic got %s %s", got.Method, got.RequestURI)
	}
}

// Scenario: The agent sends its own credential (spec model-proxy).
func TestAgentSendsItsOwnCredential(t *testing.T) {
	t.Parallel()
	a := standIn(t, "api.anthropic.com", answer("hello"))
	c := start(t, a)
	for i, header := range []http.Header{
		{"Authorization": {"Bearer own"}},
		{"Authorization": {"Bearer own", "Bearer own too"}},
		{"X-Api-Key": {"own"}},
		{"Cookie": {"sessionKey=own"}},
	} {
		if status, body := send(t, c, "POST", "/v1/messages", header); status != 200 {
			t.Fatalf("with %v: %d %q", header, status, body)
		}
		got := a.requests()[i].Header
		if auth := got["Authorization"]; len(auth) != 1 || auth[0] != "Bearer "+token {
			t.Errorf("with %v: Authorization = %q, want only the subscription token", header, auth)
		}
		for name, values := range got {
			if strings.Contains(strings.Join(values, " "), "own") {
				t.Errorf("with %v: Anthropic got %s: %q", header, name, values)
			}
		}
	}
}

// Scenario: A server that isn't Anthropic's (spec model-proxy).
func TestServerThatIsNotAnthropics(t *testing.T) {
	t.Parallel()
	unknown := standIn(t, "api.anthropic.com", answer("hello"))
	unknown.ca = "" // only the public authorities, none of which signed its certificate
	for name, a := range map[string]*anthropic{
		"an unknown authority": unknown,
		"another name":         standIn(t, "example.com", answer("hello")),
	} {
		t.Run(name, func(t *testing.T) {
			needPodman(t)
			var log bytes.Buffer
			r, err := modelproxy.Proxy{Token: token, Address: a.addr, CA: a.ca}.Start(&log)
			if err != nil {
				t.Fatalf("Start: %v\n%s", err, log.String())
			}
			if status, body := send(t, client(r), "POST", "/v1/messages", nil); status != 503 {
				t.Errorf("the agent got %d %q, want an error", status, body)
			}
			if err := r.Stop(); err != nil {
				t.Errorf("Stop: %v", err)
			}
			// Not just a server that can't be reached.
			if !strings.Contains(log.String(), "CERTIFICATE_VERIFY_FAILED") {
				t.Errorf("the log doesn't say that the certificate was refused:\n%s", log.String())
			}
			for _, got := range a.requests() {
				t.Errorf("the server got %s %s with %q", got.Method, got.RequestURI, got.Header["Authorization"])
			}
		})
	}
}

// Scenario: A long answer (spec model-proxy). Envoy gives a request 15 seconds unless told
// otherwise.
func TestLongAnswer(t *testing.T) {
	t.Parallel()
	firstRead := make(chan struct{})
	a := standIn(t, "api.anthropic.com", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, "first ")
		w.(http.Flusher).Flush()
		select {
		case <-firstRead:
		case <-time.After(10 * time.Second):
			t.Error("the agent didn't get the first part while the rest was still to come")
		}
		time.Sleep(16 * time.Second)
		io.WriteString(w, "last")
	})
	c := start(t, a)
	res, err := c.Post("http://model.gateway/v1/messages", "application/json", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	first := make([]byte, len("first "))
	if _, err := io.ReadFull(res.Body, first); err != nil {
		t.Fatal(err)
	}
	close(firstRead)
	rest, err := io.ReadAll(res.Body)
	if got := string(first) + string(rest); err != nil || got != "first last" {
		t.Errorf("the agent got %q, %v, want the whole answer", got, err)
	}
}

// Scenario: No credential (spec model-proxy).
func TestNoCredential(t *testing.T) {
	t.Parallel()
	needPodman(t)
	var out bytes.Buffer
	r, err := modelproxy.Proxy{}.Start(&out)
	if err == nil {
		r.Stop()
		t.Fatal("Start succeeded without a credential")
	}
	if !strings.Contains(err.Error(), "CLAUDE_CODE_OAUTH_TOKEN") {
		t.Errorf("Start = %v, want the missing secret named", err)
	}
}

// Scenario: A request through the proxy (spec model-proxy), mechanics: once the proxy runs, its
// token is in no process's command line, no Podman secret and not in the log, which has a line per
// request.
func TestTokenIsNowhereElse(t *testing.T) {
	t.Parallel()
	needPodman(t)
	a := standIn(t, "api.anthropic.com", answer("hello"))
	const token = "a-token-only-this-test-has"
	var out bytes.Buffer
	r, err := modelproxy.Proxy{Token: token, Address: a.addr, CA: a.ca}.Start(&out)
	if err != nil {
		t.Fatalf("Start: %v\n%s", err, out.String())
	}
	processes, err := exec.Command("ps", "-eww", "-o", "args").Output()
	if err != nil {
		t.Error(err)
	}
	ids, err := exec.Command("podman", "secret", "ls", "--quiet").Output()
	if err != nil {
		t.Error(err)
	}
	secrets := ""
	for _, id := range strings.Fields(string(ids)) {
		// Another test's secret may be gone by now.
		secret, _ := exec.Command("podman", "secret", "inspect", "--showsecret", id).Output()
		secrets += string(secret)
	}
	send(t, client(r), "POST", "/v1/messages?beta=true", nil)
	if err := r.Stop(); err != nil {
		t.Errorf("Stop: %v", err)
	}
	for where, text := range map[string]string{"a command line": string(processes), "a Podman secret": secrets, "the log": out.String()} {
		if strings.Contains(text, token) {
			t.Errorf("the token is in %s", where)
		}
	}
	if !strings.Contains(out.String(), "POST /v1/messages?beta=true 200") {
		t.Errorf("the log has no line for the request:\n%s", out.String())
	}
}

// curl is a public image with curl, pinned by digest, standing in for the agent's image.
const curl = "docker.io/library/buildpack-deps@sha256:89616a31658cb4824ce7265ae639c9240d91662ac28a88538e644b5ae277e02f"

// Scenario: A request through the proxy (spec model-proxy): from the agent's container, under
// gVisor and with no network. As for the other container tests, it is skipped without gVisor and
// the workspace group, unless LOOM_CONTAINER_TESTS is set.
func TestRequestFromTheAgentsContainer(t *testing.T) {
	t.Parallel()
	gid, err := strconv.Atoi(os.Getenv("LOOM_WORKSPACE_GID"))
	runsc := os.Getenv("LOOM_RUNSC")
	if err != nil || runsc == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_WORKSPACE_GID or LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_WORKSPACE_GID and LOOM_RUNSC are not set")
	}
	needPodman(t)
	if out, err := exec.Command("podman", "pull", curl).CombinedOutput(); err != nil {
		t.Fatalf("podman pull %s: %v\n%s", curl, err, out)
	}
	a := standIn(t, "api.anthropic.com", answer("hello from the model"))
	var log bytes.Buffer
	r, err := modelproxy.Proxy{Token: token, Address: a.addr, CA: a.ca}.Start(&log)
	if err != nil {
		t.Fatalf("Start: %v\n%s", err, log.String())
	}
	defer r.Stop()
	const socket = "/run/proxy/model.sock"
	agent := container.Agent{Runtime: runsc, Image: curl, Workspace: t.TempDir(), WorkspaceGID: gid,
		Sockets: []container.Socket{{Host: r.Socket, Path: socket}}}
	var out bytes.Buffer
	if err := agent.Run(&out, &out, "curl", "--silent", "--show-error", "--unix-socket", socket,
		"--data", "{}", "http://model.gateway/v1/messages"); err != nil || !strings.Contains(out.String(), "hello from the model") {
		t.Errorf("the agent got no answer from the model: %v\n%s", err, out.String())
	}
	if got := a.requests(); len(got) != 1 || got[0].Header.Get("Authorization") != "Bearer "+token {
		t.Errorf("Anthropic got %d requests, want one with the subscription token", len(got))
	}
}
