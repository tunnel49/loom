package envelope_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/envelope"
)

// virtualTime is the clock the retry tests give CloudKMS: waiting adds to the time it reports and
// returns at once, and an attempt's timeout runs out when the fake server says so (fire).
type virtualTime struct {
	mu      sync.Mutex
	elapsed time.Duration
	timeout time.Duration
	cancel  context.CancelFunc
}

func (v *virtualTime) sleep(ctx context.Context, d time.Duration) error {
	v.mu.Lock()
	v.elapsed += d
	v.mu.Unlock()
	return ctx.Err()
}

func (v *virtualTime) withTimeout(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(ctx)
	v.mu.Lock()
	v.timeout, v.cancel = d, cancel
	v.mu.Unlock()
	return ctx, cancel
}

// fire ends the running attempt's time, charging the timeout it was given.
func (v *virtualTime) fire() {
	v.mu.Lock()
	v.elapsed += v.timeout
	c := v.cancel
	v.mu.Unlock()
	c()
}

// flaky answers with fail(n) as the status of call n (1-based) while it is not 0, and else lets
// the working fake Cloud KMS answer.
type flaky struct {
	next  http.Handler
	fail  func(n int) int
	mu    sync.Mutex
	calls int
	hang  func(r *http.Request)
}

func (f *flaky) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.calls++
	n := f.calls
	f.mu.Unlock()
	if f.hang != nil {
		f.hang(r)
		return
	}
	if code := f.fail(n); code != 0 {
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{
			"code": code, "message": "kms says no", "status": http.StatusText(code)}})
		return
	}
	f.next.ServeHTTP(w, r)
}

func (f *flaky) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func flakyKMS(t *testing.T, f *flaky) (envelope.CloudKMS, *virtualTime) {
	f.next = &fakeKMS{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	v := &virtualTime{}
	kms := envelope.CloudKMS{Key: keyName, Token: "job-token", URL: srv.URL}.WithClock(v.sleep, v.withTimeout)
	return kms, v
}

// Scenario: Cloud KMS is unavailable for a moment (spec step-artifacts).
func TestCloudKMSUnavailableForAMoment(t *testing.T) {
	ctx := context.Background()
	// Sealing and opening each meet two 503s first.
	f := &flaky{fail: func(n int) int {
		if n == 1 || n == 2 || n == 4 || n == 5 {
			return http.StatusServiceUnavailable
		}
		return 0
	}}
	kms, _ := flakyKMS(t, f)
	sealed, err := envelope.Seal(ctx, kms, []byte("the patch"))
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}
	if f.count() != 3 {
		t.Errorf("Seal made %d calls, want 3", f.count())
	}
	plain, err := envelope.Open(ctx, kms, sealed)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if string(plain) != "the patch" {
		t.Errorf("opened %q", plain)
	}
}

// Scenario: Cloud KMS stays unavailable (spec step-artifacts).
func TestCloudKMSStaysUnavailable(t *testing.T) {
	ctx := context.Background()
	f := &flaky{fail: func(int) int { return http.StatusServiceUnavailable }}
	kms, v := flakyKMS(t, f)
	sealed := []byte("LOOMENV1\x00\x04wrapnonce-nonce-nonce")
	_, sealErr := envelope.Seal(ctx, kms, []byte("x"))
	sealCalls := f.count()
	if v.elapsed >= time.Minute {
		t.Errorf("Seal waited %s, want under a minute", v.elapsed)
	}
	v.elapsed = 0
	_, openErr := envelope.Open(ctx, kms, sealed)
	if v.elapsed >= time.Minute {
		t.Errorf("Open waited %s, want under a minute", v.elapsed)
	}
	if sealCalls < 2 || sealCalls > 10 || f.count()-sealCalls != sealCalls {
		t.Errorf("calls: Seal %d, Open %d; want several and the same", sealCalls, f.count()-sealCalls)
	}
	for name, err := range map[string]error{"Seal": sealErr, "Open": openErr} {
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, want := range []string{"503", "kms says no", "Service Unavailable"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %q lacks %q", name, err, want)
			}
		}
		if strings.Contains(err.Error(), "job-token") {
			t.Errorf("%s: %q shows the token", name, err)
		}
	}
}

// Scenario: Cloud KMS refuses a call (spec step-artifacts).
func TestCloudKMSRefusalIsNotRetried(t *testing.T) {
	ctx := context.Background()
	f := &flaky{fail: func(int) int { return http.StatusForbidden }}
	kms, _ := flakyKMS(t, f)
	_, sealErr := envelope.Seal(ctx, kms, []byte("x"))
	if f.count() != 1 {
		t.Errorf("Seal made %d calls, want 1", f.count())
	}
	_, openErr := envelope.Open(ctx, kms, []byte("LOOMENV1\x00\x04wrapnonce-nonce-nonce"))
	if f.count() != 2 {
		t.Errorf("Open made %d calls, want 1", f.count()-1)
	}
	for name, err := range map[string]error{"Seal": sealErr, "Open": openErr} {
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, want := range []string{"403", "kms says no", "Forbidden"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: %q lacks %q", name, err, want)
			}
		}
	}
}

// Scenario: Cloud KMS never answers (spec step-artifacts).
func TestCloudKMSNeverAnswers(t *testing.T) {
	ctx := context.Background()
	var v *virtualTime
	f := &flaky{}
	f.hang = func(r *http.Request) {
		// Take the call, then let the attempt's time run out; the call is not answered.
		io.Copy(io.Discard, r.Body)
		v.fire()
		<-r.Context().Done()
	}
	var kms envelope.CloudKMS
	kms, v = flakyKMS(t, f)
	_, sealErr := envelope.Seal(ctx, kms, []byte("x"))
	if v.elapsed >= time.Minute {
		t.Errorf("Seal took %s, want under a minute", v.elapsed)
	}
	v.elapsed = 0
	_, openErr := envelope.Open(ctx, kms, []byte("LOOMENV1\x00\x04wrapnonce-nonce-nonce"))
	if v.elapsed >= time.Minute {
		t.Errorf("Open took %s, want under a minute", v.elapsed)
	}
	for name, err := range map[string]error{"Seal": sealErr, "Open": openErr} {
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		if !strings.Contains(err.Error(), "Cloud KMS didn't answer") {
			t.Errorf("%s: %q does not say that Cloud KMS didn't answer", name, err)
		}
	}
}
