package magicalauth

import (
	"context"
	"time"
)

const (
	retryInitialDelay = 500 * time.Millisecond
	retryMaxDelay     = 5 * time.Second
)

// retryAttempt is one try of a retried operation. retry asks for another try;
// delay is the server-given wait before it (zero when absent).
type retryAttempt func() (retry bool, delay time.Duration, err error)

// withRetry runs attempt until it stops asking for a retry, maxAttempts tries
// were made (zero means no limit) or the next wait would pass deadline (zero
// means none), and returns the last attempt's error. Waits use capped
// exponential backoff (500ms, x2, capped at 5s), or the server delay capped at
// 5s when given. A cancelled ctx returns ctx.Err().
func withRetry(ctx context.Context, deadline time.Time, maxAttempts int, attempt retryAttempt) error {
	backoff := retryInitialDelay
	for tries := 1; ; tries++ {
		retry, delay, err := attempt()
		if !retry || (maxAttempts > 0 && tries >= maxAttempts) {
			return err
		}
		wait := backoff
		if delay > 0 {
			wait = delay
		}
		wait = min(wait, retryMaxDelay)
		backoff = min(backoff*2, retryMaxDelay)
		if !deadline.IsZero() && time.Now().Add(wait).After(deadline) {
			return err
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
