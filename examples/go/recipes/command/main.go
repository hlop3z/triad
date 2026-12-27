package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// run starts a program and returns what it printed.
func run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Stops the program when ctx ends. Its input is empty unless you set Stdin.
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s was stopped: %w", name, ctx.Err())
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok { // the exit code isn't 0
		return "", fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(string(exit.Stderr)))
	}
	if err != nil { // not installed, or not allowed to run
		return "", fmt.Errorf("can't start: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

func main() {
	commit, err := run(context.Background(), "git", "rev-parse", "--short", "HEAD")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Building commit", commit)
}
