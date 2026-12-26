package cancellation

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func slow(ctx context.Context) (string, error) {
	select {
	case <-time.After(time.Minute):
		return "done", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// region timeout

func fetch(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()

	text, err := slow(ctx) // slow must watch ctx, or it won't stop
	if errors.Is(err, context.DeadlineExceeded) {
		return "too slow", nil
	}
	return text, err
}

// endregion

// region cooperate

func worker(ctx context.Context, cleanUp func()) {
	defer cleanUp()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// do one piece of work
		}
	}
}

// endregion

func TestCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		if text, err := fetch(t.Context()); text != "too slow" || err != nil {
			t.Error(text, err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cleaned := false
		go worker(ctx, func() { cleaned = true })
		time.Sleep(20 * time.Millisecond)
		cancel()
		synctest.Wait()
		if !cleaned {
			t.Error("worker didn't clean up")
		}
	})
}
