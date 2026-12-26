package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "text")
	if err := os.WriteFile(path, []byte("b a\nB c\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run([]string{"-limit", "2", path}, &out); err != nil {
		t.Fatal(err)
	}
	if want := "    2 b\n    1 a\n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
	if run([]string{"nope"}, &out) == nil {
		t.Error("a missing file should fail")
	}
}
