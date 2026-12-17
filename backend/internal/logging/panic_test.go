package logging

import (
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFatalPanicPrivacy(t *testing.T) {
	if os.Getenv("VAULTORY_TEST_PANIC_CHILD") == "1" {
		slog.SetDefault(slog.New(JSONHandler(os.Stdout)))
		defer ExitOnPanic()
		panic("private-password-canary")
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestFatalPanicPrivacy$")
	cmd.Env = append(os.Environ(), "VAULTORY_TEST_PANIC_CHILD=1")
	output, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 2 {
		t.Fatal("panic must terminate with status2")
	}
	if strings.Contains(string(output), "private-password-canary") || strings.Contains(string(output), "goroutine") {
		t.Fatal("private panic contents escaped")
	}
	if !strings.Contains(string(output), "fatal application panic") {
		t.Fatal("fixed failure signal missing")
	}
}
