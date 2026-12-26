package decorators

import (
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// region wrap

func timed[T any](name string, f func() T) T {
	start := time.Now()
	defer func() { log.Printf("%s took %s", name, time.Since(start)) }()
	return f()
}

func loadReport() string {
	return timed("loadReport", func() string {
		return "report"
	})
}

// endregion

// region middleware

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s took %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// endregion

func TestDecorators(t *testing.T) {
	if got := loadReport(); got != "report" {
		t.Error(got)
	}
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	rec := httptest.NewRecorder()
	withLogging(ok).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 204 {
		t.Error(rec.Code)
	}
}
