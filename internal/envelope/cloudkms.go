package envelope

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// CloudKMS wraps data keys with a symmetric Cloud KMS key through its REST API, as the job's
// Workload Identity Federation identity.
type CloudKMS struct {
	// Key is the key's resource name, projects/…/locations/…/keyRings/…/cryptoKeys/….
	Key string
	// Token is the job's access token for the identity.
	Token string
	// URL is Cloud KMS's API, https://cloudkms.googleapis.com when empty.
	URL string
	// Client makes the requests, http.DefaultClient when nil.
	Client *http.Client
}

// LoomKey is the key that loom, a checkout of loom's main, names in config/sandbox/artifact-key,
// used with the job's GOOGLE_TOKEN, at CLOUDKMS_API_URL when that is set.
func LoomKey(loom string, getenv func(string) string) (CloudKMS, error) {
	name, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", "artifact-key"))
	if err != nil {
		return CloudKMS{}, err
	}
	return CloudKMS{
		Key:   strings.TrimSpace(string(name)),
		Token: getenv("GOOGLE_TOKEN"),
		URL:   getenv("CLOUDKMS_API_URL"),
	}, nil
}

// Wrap encrypts key with Cloud KMS.
func (c CloudKMS) Wrap(ctx context.Context, key []byte) ([]byte, error) {
	return c.call(ctx, "encrypt", "plaintext", "ciphertext", key)
}

// Unwrap decrypts a wrapped key with Cloud KMS.
func (c CloudKMS) Unwrap(ctx context.Context, wrapped []byte) ([]byte, error) {
	return c.call(ctx, "decrypt", "ciphertext", "plaintext", wrapped)
}

// call posts data as field to the key's method and returns the answer's out field. A refusal
// returns Cloud KMS's own status and message; the token is never in an error.
func (c CloudKMS) call(ctx context.Context, method, field, out string, data []byte) ([]byte, error) {
	base := c.URL
	if base == "" {
		base = "https://cloudkms.googleapis.com"
	}
	client := c.Client
	if client == nil {
		client = http.DefaultClient
	}
	body, err := json.Marshal(map[string]string{field: base64.StdEncoding.EncodeToString(data)})
	if err != nil {
		return nil, err
	}
	url := strings.TrimSuffix(base, "/") + "/v1/" + c.Key + ":" + method
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("cloud kms %s: %w", method, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("cloud kms %s: %w", method, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("cloud kms %s: reading the answer: %w", method, err)
	}
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error struct {
				Status  string `json:"status"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			return nil, fmt.Errorf("cloud kms %s of %s: %s %s: %s", method, c.Key, resp.Status, e.Error.Status, e.Error.Message)
		}
		return nil, fmt.Errorf("cloud kms %s of %s: %s", method, c.Key, resp.Status)
	}
	var ans map[string]any
	if err := json.Unmarshal(raw, &ans); err != nil {
		return nil, fmt.Errorf("cloud kms %s: unreadable answer: %w", method, err)
	}
	s, _ := ans[out].(string)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) == 0 {
		return nil, fmt.Errorf("cloud kms %s: the answer holds no %s", method, out)
	}
	return b, nil
}
