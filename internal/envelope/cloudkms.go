package envelope

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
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

	clock *clock // nil for real time; set by tests
}

// FromSettings is the key that the job's ARTIFACT_KEY names, one of the organization's settings
// (.github/actions/settings), used with its GOOGLE_TOKEN, at CLOUDKMS_API_URL when that is set.
func FromSettings(getenv func(string) string) (CloudKMS, error) {
	key := getenv("ARTIFACT_KEY")
	if key == "" {
		return CloudKMS{}, errors.New("ARTIFACT_KEY is missing: it belongs in settings.env on the branch environment")
	}
	return CloudKMS{Key: key, Token: getenv("GOOGLE_TOKEN"), URL: getenv("CLOUDKMS_API_URL")}, nil
}

// Wrap encrypts key with Cloud KMS.
func (c CloudKMS) Wrap(ctx context.Context, key []byte) ([]byte, error) {
	return c.call(ctx, "encrypt", "plaintext", "ciphertext", key)
}

// Unwrap decrypts a wrapped key with Cloud KMS.
func (c CloudKMS) Unwrap(ctx context.Context, wrapped []byte) ([]byte, error) {
	return c.call(ctx, "decrypt", "ciphertext", "plaintext", wrapped)
}

// Cloud KMS is called up to attempts times; a call gets attemptTimeout to answer, and the waits
// between calls double from firstWait. Worst case: 5*8s + (1+2+4+8)s = 55s, under a minute.
const (
	attempts       = 5
	attemptTimeout = 8 * time.Second
	firstWait      = time.Second
)

// clock is what the retries wait with, so that tests need not wait in real time.
type clock struct {
	sleep       func(ctx context.Context, d time.Duration) error
	withTimeout func(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc)
}

func realClock() clock {
	return clock{
		sleep: func(ctx context.Context, d time.Duration) error {
			t := time.NewTimer(d)
			defer t.Stop()
			select {
			case <-t.C:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		withTimeout: context.WithTimeout,
	}
}

// call posts data as field to the key's method and returns the answer's out field. A call that
// fails for a moment (429, 500, 502, 503, 504, a broken connection, no answer within
// attemptTimeout) is repeated with growing waits, up to attempts calls. Any other refusal ends
// at once. An error carries Cloud KMS's own status and message; the token is never in one.
func (c CloudKMS) call(ctx context.Context, method, field, out string, data []byte) ([]byte, error) {
	clk := realClock()
	if c.clock != nil {
		clk = *c.clock
	}
	wait := firstWait
	for i := 1; ; i++ {
		b, retry, err := c.attempt(ctx, clk, method, field, out, data)
		if err == nil {
			return b, nil
		}
		if !retry || ctx.Err() != nil {
			return nil, err
		}
		if i == attempts {
			return nil, fmt.Errorf("%w (gave up after %d calls)", err, i)
		}
		if serr := clk.sleep(ctx, wait); serr != nil {
			return nil, fmt.Errorf("cloud kms %s: %w", method, serr)
		}
		wait *= 2
	}
}

// attempt makes one call; retry says that a later call may succeed.
func (c CloudKMS) attempt(parent context.Context, clk clock, method, field, out string, data []byte) ([]byte, bool, error) {
	ctx, cancel := clk.withTimeout(parent, attemptTimeout)
	defer cancel()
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
		return nil, false, err
	}
	url := strings.TrimSuffix(base, "/") + "/v1/" + c.Key + ":" + method
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, false, fmt.Errorf("cloud kms %s: %w", method, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, true, transportErr(parent, ctx, method, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, true, transportErr(parent, ctx, method, err)
	}
	if resp.StatusCode != http.StatusOK {
		retry := false
		switch resp.StatusCode {
		case 429, 500, 502, 503, 504:
			retry = true
		}
		var e struct {
			Error struct {
				Status  string `json:"status"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Error.Message != "" {
			return nil, retry, fmt.Errorf("cloud kms %s of %s: %s %s: %s", method, c.Key, resp.Status, e.Error.Status, e.Error.Message)
		}
		return nil, retry, fmt.Errorf("cloud kms %s of %s: %s", method, c.Key, resp.Status)
	}
	var ans map[string]any
	if err := json.Unmarshal(raw, &ans); err != nil {
		return nil, false, fmt.Errorf("cloud kms %s: unreadable answer: %w", method, err)
	}
	s, _ := ans[out].(string)
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) == 0 {
		return nil, false, fmt.Errorf("cloud kms %s: the answer holds no %s", method, out)
	}
	return b, false, nil
}

// transportErr words a failed call; when only the attempt's own time ran out, Cloud KMS didn't
// answer.
func transportErr(parent, attempt context.Context, method string, err error) error {
	if parent.Err() == nil && attempt.Err() != nil {
		return fmt.Errorf("cloud kms %s: Cloud KMS didn't answer within %s", method, attemptTimeout)
	}
	return fmt.Errorf("cloud kms %s: %w", method, err)
}
