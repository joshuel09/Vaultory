package logging

import (
	"log/slog"
	"os"
)

// ExitOnPanic must be deferred directly by an application goroutine. Preserve
// crash semantics without the runtime printing private panic values or stacks.
func ExitOnPanic() {
	if recover() != nil {
		slog.Error("fatal application panic")
		os.Exit(2)
	}
}
