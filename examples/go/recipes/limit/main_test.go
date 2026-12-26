package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func Example() {
	main()
	// Output:
	// small-a.png
	// error: notes.txt is not an image
	// small-b.png
}

func TestLimit(t *testing.T) {
	var running, peak atomic.Int32
	runAll(t.Context(), make([]int, 20), 2, func(context.Context, int) (int, error) {
		now := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		time.Sleep(time.Millisecond)
		return 0, nil
	})
	if peak.Load() > 2 {
		t.Errorf("%d ran at once, want at most 2", peak.Load())
	}
}
