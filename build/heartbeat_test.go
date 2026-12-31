package build_test

import (
	"testing"
	"time"

	"github.com/tunnel49/loom/build"
)

// Case (spec change-build): production keeps 30 seconds. Only a test that runs against Temporal's server shortens it, and
// it is parallel, so it runs after the serial tests.
func TestTheHeartbeatIsThirtySecondsUnlessATestShortensIt(t *testing.T) {
	if got := build.Heartbeat(); got != 30*time.Second {
		t.Errorf("the heartbeat is %s, want 30s", got)
	}
}
