package logging

import (
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestFatalPanicPrivacy(t *testing.T) {
	if mode := os.Getenv("VAULTORY_TEST_PANIC_CHILD"); mode != "" {
		slog.SetDefault(slog.New(JSONHandler(os.Stdout)))
		RunFatal(func() {
			defer slog.Info("cleanup complete")
			if mode == "nil" {
				panic(nil)
			}
			panic("private-password-canary")
		})
		return
	}
	for _, scenario := range []struct{ mode, compatibility string }{{"string", "0"}, {"nil", "0"}, {"string", "1"}, {"nil", "1"}} {
		t.Run(scenario.mode+"/panicnil="+scenario.compatibility, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFatalPanicPrivacy$")
			cmd.Env = append(os.Environ(), "VAULTORY_TEST_PANIC_CHILD="+scenario.mode, "GODEBUG=panicnil="+scenario.compatibility)
			output, err := cmd.CombinedOutput()
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 2 {
				t.Fatal("panic must terminate with status2")
			}
			if strings.Contains(string(output), "private-password-canary") || strings.Contains(string(output), "goroutine") {
				t.Fatal("private panic contents escaped")
			}
			if !strings.Contains(string(output), "cleanup complete") {
				t.Fatal("work defers did not complete")
			}
			if !strings.Contains(string(output), "fatal application panic") {
				t.Fatal("fixed failure signal missing")
			}
		})
	}
}

func TestRunFatalNormalReturn(t *testing.T) {
	called := false
	RunFatal(func() { called = true })
	if !called {
		t.Fatal("work was not called")
	}
}
