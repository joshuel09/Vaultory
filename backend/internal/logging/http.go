package logging

import (
	"log"
	"log/slog"
)

// HTTPErrorLogger retains a failure signal without net/http's panic value,
// peer address or stack, all of which may contain private request content.
func HTTPErrorLogger(logger *slog.Logger) *log.Logger {
	return log.New(httpDiagnosticWriter{logger}, "", 0)
}

type httpDiagnosticWriter struct{ logger *slog.Logger }

func (w httpDiagnosticWriter) Write(p []byte) (int, error) {
	w.logger.Error("HTTP server diagnostic")
	return len(p), nil
}
