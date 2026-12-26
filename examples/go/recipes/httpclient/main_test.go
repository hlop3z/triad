package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchUser(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/users/1", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"id":1,"name":"Ada"}`)) })
	mux.HandleFunc("/users/3", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) })
	mux.HandleFunc("/users/4", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("not json")) })
	mux.HandleFunc("/users/5", func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	server := httptest.NewServer(mux)
	defer server.Close()
	client := &http.Client{Timeout: 100 * time.Millisecond}

	if user, err := fetchUser(t.Context(), client, server.URL, 1); err != nil || user.Name != "Ada" {
		t.Error(user, err)
	}
	if _, err := fetchUser(t.Context(), client, server.URL, 2); !errors.Is(err, ErrNotFound) {
		t.Error(err)
	}
	for _, id := range []int{3, 4, 5} {
		if _, err := fetchUser(t.Context(), client, server.URL, id); err == nil {
			t.Errorf("user %d should fail", id)
		}
	}
}
