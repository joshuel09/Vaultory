// Package logging constrains operational logs to non-content diagnostics.
package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
)

// JSONHandler never serializes error messages, which may contain credentials,
// SQL detail, or collector content. Call sites retain their operation message.
func JSONHandler(w io.Writer) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key != "error" {
			return a
		}
		value := a.Value.Any()
		attrs := []any{slog.String("type", fmt.Sprintf("%T", value))}
		if err, ok := value.(error); ok {
			var state interface{ SQLState() string }
			if errors.As(err, &state) {
				code := state.SQLState()
				safe := len(code) == 5
				for _, c := range code {
					if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
						safe = false
					}
				}
				if safe {
					attrs = append(attrs, slog.String("sqlstate", code))
				}
			}
		}
		return slog.Group("error", attrs...)
	}})
}
