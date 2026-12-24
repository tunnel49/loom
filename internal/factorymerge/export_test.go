package factorymerge

import "time"

// SetWaits changes how often and for how long the queue's answer is asked for, and gives what puts it back.
func SetWaits(every, total time.Duration) (restore func()) {
	e, t := pollEvery, giveUp
	pollEvery, giveUp = every, total
	return func() { pollEvery, giveUp = e, t }
}
