package command

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestInput(t *testing.T) {
	// region input
	cmd := exec.Command("git", "hash-object", "--stdin")
	cmd.Stdin = strings.NewReader("hello")
	out, err := cmd.Output()
	// endregion
	if err != nil || !strings.HasPrefix(string(out), "b6fc4c6") {
		t.Errorf("got %q, %v", out, err)
	}
}

func TestLive(t *testing.T) {
	// region live
	// Without these two lines, the output is thrown away.
	cmd := exec.Command("git", "--version")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	// endregion
	if err != nil {
		t.Error(err)
	}
}
