package users

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"testing/synctest"
)

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

var errHang = errors.New("hang until cancelled")

// fakeStore plays back one error per call; the last one repeats.
type fakeStore struct {
	errs  []error
	calls int
}

func (s *fakeStore) Fetch(ctx context.Context, _ int) (string, error) {
	err := s.errs[min(s.calls, len(s.errs)-1)]
	s.calls++
	if err == errHang {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return "Ada", err
}

func TestHandle(t *testing.T) {
	tests := []struct {
		name   string
		errs   []error
		status int
		calls  int
	}{
		{"success after retry", []error{ErrConnLost, nil}, http.StatusOK, 2},
		{"not found is not retried", []error{ErrNoRow}, http.StatusNotFound, 1},
		{"retries run out", []error{ErrConnLost}, http.StatusServiceUnavailable, 3},
		{"deadline", []error{errHang}, http.StatusServiceUnavailable, 1},
		{"unexpected error is not retried", []error{errors.New("bug")}, http.StatusInternalServerError, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { // fake clock: no real waiting
				store := &fakeStore{errs: tt.errs}
				status, _ := Handle(t.Context(), store, 42)
				if status != tt.status || store.calls != tt.calls {
					t.Errorf("got status %d after %d calls, want %d after %d",
						status, store.calls, tt.status, tt.calls)
				}
			})
		})
	}
}

func TestHandleCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if status, _ := Handle(ctx, &fakeStore{errs: []error{errHang}}, 42); status != 499 {
		t.Errorf("got status %d, want 499", status)
	}
}

func TestFindHidesDriverError(t *testing.T) {
	_, err := Find(t.Context(), &fakeStore{errs: []error{ErrConnLost}}, 42)
	if !errors.Is(err, ErrUnavailable) || errors.Is(err, ErrConnLost) {
		t.Errorf("got %v, want a match for ErrUnavailable only", err)
	}
	if want := "find user 42: user store unavailable: connection lost"; err.Error() != want {
		t.Errorf("got %q, want %q", err, want)
	}
}
