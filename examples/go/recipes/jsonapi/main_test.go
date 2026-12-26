package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	routes := (&Server{}).routes()
	tests := []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"POST", "/notes", `{"text":"hi"}`, 201, `{"id":1,"text":"hi"}`},
		{"GET", "/notes/1", "", 200, `{"id":1,"text":"hi"}`},
		{"GET", "/notes/2", "", 404, `{"detail":"note not found"}`},
		{"GET", "/notes/x", "", 422, `{"detail":"id must be a number"}`},
		{"POST", "/notes", `{"text":""}`, 422, `{"detail":"text is required"}`},
		{"POST", "/notes", `{`, 400, `{"detail":"body must be a JSON note"}`},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body)))
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != tt.status || got != tt.want {
			t.Errorf("%s %s: got %d %s, want %d %s", tt.method, tt.path, rec.Code, got, tt.status, tt.want)
		}
	}
}
