package logging

import (
	"log/slog"
	"os"
)

// RunFatal runs an application goroutine's work. Unexpected failure stays fatal
// without printing panic contents, including legacy panic(nil) compatibility mode.
func RunFatal(work func()) {
	completed := false
	defer func() {
		if !completed {
			_ = recover()
			slog.Error("fatal application panic")
			os.Exit(2)
		}
	}()
	work()
	completed = true
}
