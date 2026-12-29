package build_test

import (
	"flag"
	"testing"
	"time"

	"github.com/tunnel49/loom/build"
)

// Scenario: Loom's tests in build/ in the agent's container (spec agent-sandbox). Production keeps 30 seconds: only a
// test that runs against Temporal's server shortens it, and it is parallel, so it runs after the serial tests.
func TestTheHeartbeatIsThirtySecondsUnlessATestShortensIt(t *testing.T) {
	if got := build.Heartbeat(); got != 30*time.Second {
		t.Errorf("the heartbeat is %s, want 30s", got)
	}
}

// Scenario: Loom's tests in build/ in the agent's container (spec agent-sandbox). Without -parallel, 12 tests run at once.
func TestTwelveTestsRunAtOnceByDefault(t *testing.T) {
	f := flag.Lookup("test.parallel")
	set := false
	flag.Visit(func(g *flag.Flag) { set = set || g == f })
	if !set && f.Value.String() != "12" {
		t.Errorf("-test.parallel is %s, want 12", f.Value)
	}
}
