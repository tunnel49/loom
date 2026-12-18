package envelope_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
)

const keyName = "projects/t49-abc123/locations/europe-north1/keyRings/t49-def456/cryptoKeys/t49-ghi789"

// fakeKMS answers Cloud KMS's encrypt and decrypt for one key and one token, wrapping by XOR, and
// refuses with Google's error answer when refuse is set.
type fakeKMS struct {
	mu       sync.Mutex
	refuse   string
	requests []string
}

func (f *fakeKMS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	refuse := f.refuse
	f.mu.Unlock()
	if refuse != "" {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
			"code": 403, "message": refuse, "status": "PERMISSION_DENIED"}})
		return
	}
	if r.Header.Get("Authorization") != "Bearer job-token" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var in map[string]string
	json.NewDecoder(r.Body).Decode(&in)
	var field, out string
	switch r.URL.Path {
	case "/v1/" + keyName + ":encrypt":
		field, out = "plaintext", "ciphertext"
	case "/v1/" + keyName + ":decrypt":
		field, out = "ciphertext", "plaintext"
	default:
		http.NotFound(w, r)
		return
	}
	b, err := base64.StdEncoding.DecodeString(in[field])
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{out: base64.StdEncoding.EncodeToString(xor(b))})
}

func cloudKMS(t *testing.T) (*fakeKMS, envelope.CloudKMS) {
	f := &fakeKMS{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, envelope.CloudKMS{Key: keyName, Token: "job-token", URL: srv.URL}
}

// Task 4.1b, scenario "Downloading a run's artifacts": the data key is wrapped and unwrapped by
// Cloud KMS for the named key, with the job's token.
func TestCloudKMSWrapsTheDataKey(t *testing.T) {
	ctx := context.Background()
	f, kms := cloudKMS(t)
	sealed, err := envelope.Seal(ctx, kms, []byte("the facts"))
	if err != nil {
		t.Fatal(err)
	}
	opened, err := envelope.Open(ctx, kms, sealed)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(opened, []byte("the facts")) {
		t.Errorf("opened %q", opened)
	}
	want := []string{"POST /v1/" + keyName + ":encrypt", "POST /v1/" + keyName + ":decrypt"}
	if strings.Join(f.requests, "\n") != strings.Join(want, "\n") {
		t.Errorf("requests:\n%s\nwant:\n%s", strings.Join(f.requests, "\n"), strings.Join(want, "\n"))
	}
}

// Task 4.1b, scenario "A workflow from another branch": when Cloud KMS refuses, sealing and
// opening stop with Cloud KMS's own message, and never show the token.
func TestCloudKMSRefusalKeepsItsMessage(t *testing.T) {
	ctx := context.Background()
	f, kms := cloudKMS(t)
	sealed, err := envelope.Seal(ctx, kms, []byte("the patch"))
	if err != nil {
		t.Fatal(err)
	}
	refusal := "Permission 'cloudkms.cryptoKeyVersions.useToDecrypt' denied on resource"
	f.mu.Lock()
	f.refuse = refusal
	f.mu.Unlock()
	_, sealErr := envelope.Seal(ctx, kms, []byte("x"))
	_, openErr := envelope.Open(ctx, kms, sealed)
	for name, err := range map[string]error{"Seal": sealErr, "Open": openErr} {
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		if !strings.Contains(err.Error(), refusal) || !strings.Contains(err.Error(), "PERMISSION_DENIED") {
			t.Errorf("%s: %q does not hold Cloud KMS's message", name, err)
		}
		if strings.Contains(err.Error(), "job-token") {
			t.Errorf("%s: %q shows the token", name, err)
		}
	}
}
