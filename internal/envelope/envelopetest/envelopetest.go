// Package envelopetest is a stand-in Cloud KMS for the tests of the jobs that use package envelope.
package envelopetest

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
)

const (
	// Key is the resource name of the key the stand-in holds.
	Key = "projects/p/locations/l/keyRings/r/cryptoKeys/k"
	// Token is the access token it takes.
	Token = "a-google-token"
)

// CloudKMS serves Cloud KMS's encrypt and decrypt for Key and Token, wrapping by XOR. With a
// refusal, it answers every call after the first allowed ones with it.
func CloudKMS(t *testing.T, refusal string, allowed int32) envelope.CloudKMS {
	t.Helper()
	return serve(t, refusal, allowed, http.StatusForbidden, "PERMISSION_DENIED")
}

// ExpiringCloudKMS is CloudKMS for a sign-in that runs out: it works for the first allowed calls and answers
// 401 to every one after, as Cloud KMS does for a Google token that has expired.
func ExpiringCloudKMS(t *testing.T, allowed int32) envelope.CloudKMS {
	t.Helper()
	return serve(t, "Request had invalid authentication credentials.", allowed, http.StatusUnauthorized, "UNAUTHENTICATED")
}

func serve(t *testing.T, refusal string, allowed int32, code int, status string) envelope.CloudKMS {
	t.Helper()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if refusal != "" && calls.Add(1) > allowed || r.Header.Get("Authorization") != "Bearer "+Token {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
				"status": status, "message": refusal}})
			return
		}
		from, to := "plaintext", "ciphertext"
		if strings.HasSuffix(r.URL.Path, ":decrypt") {
			from, to = to, from
		}
		var in map[string]string
		json.NewDecoder(r.Body).Decode(&in)
		data, err := base64.StdEncoding.DecodeString(in[from])
		if err != nil || !strings.HasPrefix(r.URL.Path, "/v1/"+Key+":") {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		for i := range data {
			data[i] ^= 0x5a
		}
		json.NewEncoder(w).Encode(map[string]string{to: base64.StdEncoding.EncodeToString(data)})
	}))
	t.Cleanup(srv.Close)
	return envelope.CloudKMS{Key: Key, Token: Token, URL: srv.URL}
}
