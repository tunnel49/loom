package build

import (
	"sync"
	"testing"
	"time"
)

// About and Running give what the bars of a step's run say, which Temporal's page shows after the bar's name.
func (s Step) About() string           { return s.about() }
func (s Step) Running(id int64) string { return s.running(id) }

// Title is the title of the step's run.
func (s Step) Title() string { return s.title() }

// LockType is the type of a lock's workflow, which Temporal's page shows.
const LockType = lockType

// OpenFlow gives the flow that is open in a repository, if one is.
var OpenFlow = openFlow

// AskedBy gives who asked for a flow, from the job's environment.
var AskedBy = askedBy

var (
	shortening sync.Mutex
	users      int
)

// ShortenWaits has the waits of the Activities and flows that a test against Temporal's server would sit through, a
// tenth of what production uses: the heartbeat (and so how long Temporal waits for a lost job), the pause before a
// lost job's Activity is tried again, and the interval and limit of the tries that `every` makes. The number of tries
// stays the same. It is for tests that run against Temporal's server, which call it after t.Parallel, when the tests
// that check the 30 seconds with a stand-in clock have ended. When the last test that called it has ended, production's
// timing is back.
func ShortenWaits(t *testing.T) {
	t.Helper()
	shortening.Lock()
	defer shortening.Unlock()
	users++
	waitDivisor.Store(10)
	t.Cleanup(func() {
		shortening.Lock()
		defer shortening.Unlock()
		if users--; users == 0 {
			waitDivisor.Store(1)
		}
	})
}

// Heartbeat is how often an Activity that waits tells Temporal that it lives.
func Heartbeat() time.Duration { return heartbeat() }
