// Package logging constrains operational logs to non-content diagnostics.
package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
)

type errorDiagnostic struct {
	Type     string `json:"type"`
	SQLState string `json:"sqlstate,omitempty"`
}

// JSONHandler never serializes error messages, which may contain credentials,
// SQL detail, or collector content. Call sites retain their operation message.
func JSONHandler(w io.Writer) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
		// ReplaceAttr skips group containers; drop every supplied error-group leaf.
		for _, group := range groups {
			if group == "error" {
				return slog.Attr{}
			}
		}
		if a.Key != "error" {
			return a
		}
		value := a.Value.Any()
		diagnostic := errorDiagnostic{Type: fmt.Sprintf("%T", value)}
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
					diagnostic.SQLState = code
				}
			}
		}
		// A typed JSON value preserves the diagnostic shape without exposing its
		// generated fields to the supplied-group filter above.
		return slog.Any("error", diagnostic)
	}})
}
