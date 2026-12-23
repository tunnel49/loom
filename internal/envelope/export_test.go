package envelope

import (
	"context"
	"time"
)

// WithClock makes c wait and time out with the given functions instead of real time.
func (c CloudKMS) WithClock(sleep func(context.Context, time.Duration) error, withTimeout func(context.Context, time.Duration) (context.Context, context.CancelFunc)) CloudKMS {
	c.clock = &clock{sleep: sleep, withTimeout: withTimeout}
	return c
}
