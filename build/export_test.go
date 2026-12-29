package build

import "time"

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

// ShortenHeartbeat has the heartbeat of the Activities that wait, and so how long Temporal waits for a lost job, a
// tenth of what production uses. It is for tests that run against Temporal's server, which call it after t.Parallel,
// when the tests that check the 30 seconds with a stand-in clock have ended.
func ShortenHeartbeat() { heartbeatDivisor.Store(10) }

// Heartbeat is how often an Activity that waits tells Temporal that it lives.
func Heartbeat() time.Duration { return heartbeat() }
