// Package users looks up users in a store that can fail.
package users

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"time"
)

// region define

// Callers may test for these with errors.Is.
var (
	ErrNotFound    = errors.New("user not found")
	ErrUnavailable = errors.New("user store unavailable") // temporary
)

// endregion

// Errors the store is documented to return.
var (
	ErrNoRow    = errors.New("no row")
	ErrConnLost = errors.New("connection lost")
)

type Store interface {
	Fetch(ctx context.Context, id int) (string, error)
}

// region translate

func Find(ctx context.Context, s Store, id int) (string, error) {
	name, err := s.Fetch(ctx, id)
	switch {
	case err == nil:
		return name, nil
	case errors.Is(err, ErrNoRow):
		return "", fmt.Errorf("find user %d: %w", id, ErrNotFound)
	case errors.Is(err, ErrConnLost):
		// %w: part of our contract. %v: detail callers can't depend on.
		return "", fmt.Errorf("find user %d: %w: %v", id, ErrUnavailable, err)
	default:
		return "", fmt.Errorf("find user %d: %w", id, err)
	}
}

// endregion

func FindWithRetry(ctx context.Context, s Store, id, attempts int) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second) // covers all attempts
	defer cancel()

	for attempt := 1; ; attempt++ {
		name, err := Find(ctx, s, id)
		if err == nil || !errors.Is(err, ErrUnavailable) || attempt >= attempts {
			return name, err
		}
		select {
		case <-time.After(rand.N(50 * time.Millisecond << attempt)):
		case <-ctx.Done():
			return "", fmt.Errorf("%w (last error: %w)", ctx.Err(), err)
		}
	}
}

// region boundary

// Handle is the boundary: log once, and return a safe message.
func Handle(ctx context.Context, s Store, id int) (int, string) {
	name, err := FindWithRetry(ctx, s, id, 3)
	switch {
	case err == nil:
		return http.StatusOK, name
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, "User not found."
	case errors.Is(err, context.Canceled):
		return 499, "" // the caller has gone; not our failure
	case errors.Is(err, ErrUnavailable), errors.Is(err, context.DeadlineExceeded):
		slog.ErrorContext(ctx, "find user failed", "user_id", id, "err", err)
		return http.StatusServiceUnavailable, "Please try again shortly."
	default:
		slog.ErrorContext(ctx, "unexpected error", "user_id", id, "err", err)
		return http.StatusInternalServerError, "Something went wrong."
	}
}

// endregion
