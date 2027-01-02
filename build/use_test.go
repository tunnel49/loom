package build_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"sync"
	"testing"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// temporalServer starts Temporal's local server, the program that LOOM_TEMPORAL names. Without it the
// test is skipped, but fails in ci.
func temporalServer(t *testing.T) *testsuite.DevServer {
	t.Helper()
	program := os.Getenv("LOOM_TEMPORAL")
	if program == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("LOOM_TEMPORAL is not set")
		}
		t.Skip("no Temporal server: LOOM_TEMPORAL is not set")
	}
	t.Parallel()
	// Tests that run against Temporal's server wait for a lost job (4 heartbeats, two minutes at 30 seconds) and between tries. They run
	// after the serial tests, which check the 30 seconds with a stand-in clock, have ended, but only if the test is parallel:
	// a test with subtests that call this has to call t.Parallel itself before them, as a subtest's t.Parallel
	// waits only for its parent.
	build.ShortenWaits(t)
	var lastErr error
	for try := 1; try <= startTries; try++ {
		ctx, cancel := context.WithCancel(context.Background())
		watch := &watchForAddressInUse{out: os.Stderr, cancel: cancel}
		server, err := testsuite.StartDevServer(ctx, testsuite.DevServerOptions{ExistingPath: program, LogLevel: "error", Stderr: watch})
		if err == nil {
			// The context stays valid until the test has ended.
			t.Cleanup(func() {
				_ = server.Stop()
				cancel()
			})
			return server
		}
		cancel()
		if !watch.seen() {
			t.Fatal(err)
		}
		lastErr = err
		t.Logf("the server found its port taken (try %d of %d): %v", try, startTries, err)
	}
	t.Fatalf("the server found its port taken in each of %d tries: %v", startTries, lastErr)
	return nil
}

// startTries is how many times a server is started when another one has taken a port that it picks itself.
const startTries = 5

// watchForAddressInUse passes what the server writes on to out, looks for "address already in use" in it, also when the words are
// split over two writes, and cancels the context of that start when it finds them.
type watchForAddressInUse struct {
	out    io.Writer
	cancel context.CancelFunc
	mu     sync.Mutex
	tail   string
	found  bool
}

const addressInUse = "address already in use"

func (w *watchForAddressInUse) Write(p []byte) (int, error) {
	w.mu.Lock()
	text := w.tail + string(p)
	if !w.found && strings.Contains(text, addressInUse) {
		w.found = true
		w.cancel()
	}
	if len(text) >= len(addressInUse) {
		text = text[len(text)-len(addressInUse)+1:]
	}
	w.tail = text
	w.mu.Unlock()
	return w.out.Write(p)
}

func (w *watchForAddressInUse) seen() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.found
}

// Scenario: none (a helper of the tests in build/, no spec scenario): the writer finds the words in one write, split over two, and not
// when they are not there.
func TestTheWriterFindsAddressInUse(t *testing.T) {
	for name, tc := range map[string]struct {
		writes []string
		found  bool
	}{
		"in one write":    {[]string{"failed listening: bind: address already in use\n"}, true},
		"split over two":  {[]string{"bind: address already", " in use\n"}, true},
		"split over many": {[]string{"bind: addr", "ess alre", "ady in", " use"}, true},
		"not there":       {[]string{"bind: address ", "taken\n", "already in the log, in use"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			cancelled := false
			w := &watchForAddressInUse{out: &out, cancel: func() { cancelled = true }}
			for _, s := range tc.writes {
				if n, err := w.Write([]byte(s)); err != nil || n != len(s) {
					t.Fatalf("Write = %d, %v", n, err)
				}
			}
			if w.seen() != tc.found || cancelled != tc.found {
				t.Errorf("seen = %v, cancelled = %v, want %v", w.seen(), cancelled, tc.found)
			}
			if out.String() != strings.Join(tc.writes, "") {
				t.Errorf("passed on %q", out.String())
			}
		})
	}
}
