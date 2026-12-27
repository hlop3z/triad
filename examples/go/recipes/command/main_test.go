package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The test program runs itself as the slow command.
func TestMain(m *testing.M) {
	if os.Getenv("SLEEP") != "" {
		time.Sleep(time.Minute)
		return
	}
	os.Exit(m.Run())
}

func TestRun(t *testing.T) {
	if out, err := run(t.Context(), "git", "--version"); err != nil || !strings.HasPrefix(out, "git version") {
		t.Errorf("got %q, %v", out, err)
	}
	if _, err := run(t.Context(), "git", "nope"); err == nil || !strings.Contains(err.Error(), "not a git command") {
		t.Errorf("should include stderr: %v", err)
	}
	if _, err := run(t.Context(), "no-such-program"); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestTimeout(t *testing.T) {
	t.Setenv("SLEEP", "1")
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	if _, err := run(ctx, os.Args[0]); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
}
