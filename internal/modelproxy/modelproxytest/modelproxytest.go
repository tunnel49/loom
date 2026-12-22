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
	"encoding/pem"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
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
