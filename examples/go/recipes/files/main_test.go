package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	log, report := filepath.Join(t.TempDir(), "log"), filepath.Join(t.TempDir(), "report")
	if err := os.WriteFile(log, []byte("WARN a\nINFO b\nWARN c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{log, report}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(report); err != nil || string(got) != "INFO,1\nWARN,2\n" {
		t.Errorf("got %q, %v", got, err)
	}
	if run([]string{"nope", report}) == nil {
		t.Error("a missing log should fail")
	}
}
