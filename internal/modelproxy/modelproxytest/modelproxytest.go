// Package modelproxytest is a stand-in for Anthropic, for tests of the model proxy and of what uses
// it.
package modelproxytest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Anthropic stands in for api.anthropic.com: a TLS server on the host, which the proxy's container
// reaches. It records the requests it gets.
type Anthropic struct {
	*httptest.Server
	Addr string // host:port, as the proxy reaches it
	CA   string // the PEM file of the authority that signed its certificate

	mu  sync.Mutex
	got []*Request
}

// Request is a request as Anthropic gets it.
type Request struct {
	*http.Request
	Text string // its body
}

// Requests are those it got so far.
func (a *Anthropic) Requests() []*Request {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.got
}

// New starts a stand-in whose certificate is for name and which answers with handler.
func New(t *testing.T, name string, handler http.HandlerFunc) *Anthropic {
	t.Helper()
	a := &Anthropic{}
	ln, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, _ := net.SplitHostPort(ln.Addr().String())
	// Podman's name for the host. The host's own address doesn't do: with pasta, Podman's network
	// for rootless containers since 5.0, the container has that address itself.
	a.Addr = net.JoinHostPort("host.containers.internal", port)
	a.Server = &httptest.Server{Listener: ln, Config: &http.Server{
		ErrorLog: log.New(io.Discard, "", 0), // a refused handshake is expected in some tests
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("%s %s: %v", r.Method, r.RequestURI, err)
			}
			a.mu.Lock()
			a.got = append(a.got, &Request{r, string(body)})
			a.mu.Unlock()
			handler(w, r)
		}),
	}}
	cert, ca := certificate(t, name)
	a.TLS = &tls.Config{Certificates: []tls.Certificate{cert}}
	a.StartTLS()
	t.Cleanup(a.Close)
	a.CA = filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(a.CA, ca, 0o644); err != nil {
		t.Fatal(err)
	}
	return a
}

// Answer is a handler that answers with text.
func Answer(text string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, text) }
}

// ToolCall is the model asking its client to use a tool.
type ToolCall struct {
	Name  string
	Input map[string]any
}

// Model is a handler that answers as the model does, streamed: with the calls, one per request, and
// then with text. A call without a name is the model saying the text, where the client may take it as done.
func Model(text string, calls ...ToolCall) http.HandlerFunc {
	var requests atomic.Int32
	return func(w http.ResponseWriter, _ *http.Request) {
		n := int(requests.Add(1))
		block, delta, stop := map[string]any{"type": "text", "text": ""}, map[string]any{"type": "text_delta", "text": text}, "end_turn"
		if n <= len(calls) && calls[n-1].Name != "" {
			call := calls[n-1]
			input, _ := json.Marshal(call.Input)
			block = map[string]any{"type": "tool_use", "id": fmt.Sprintf("call%d", n), "name": call.Name, "input": map[string]any{}}
			delta, stop = map[string]any{"type": "input_json_delta", "partial_json": string(input)}, "tool_use"
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, event := range []map[string]any{
			{"type": "message_start", "message": map[string]any{"id": fmt.Sprintf("message%d", n), "type": "message", "role": "assistant",
				"model": "stand-in", "content": []any{}, "usage": map[string]any{"input_tokens": 1, "output_tokens": 1}}},
			{"type": "content_block_start", "index": 0, "content_block": block},
			{"type": "content_block_delta", "index": 0, "delta": delta},
			{"type": "content_block_stop", "index": 0},
			{"type": "message_delta", "delta": map[string]any{"stop_reason": stop}, "usage": map[string]any{"output_tokens": 1}},
			{"type": "message_stop"},
		} {
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event["type"], data)
		}
	}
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
