// Package logging constrains operational logs to non-content diagnostics.
package logging

import (
	"context"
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
	return errorGroupHandler{next: slog.NewJSONHandler(w, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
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
		// Keep the existing diagnostic object shape without exposing raw values.
		return slog.Any("error", diagnostic)
	}})}
}

// Normalize whole groups before the standard handler: ReplaceAttr skips their
// containers, and deleting every leaf can leave its group state unbalanced.
type redactedErrorGroup struct{}

func (redactedErrorGroup) Error() string { return "structured error redacted" }

func sanitizeGroup(a slog.Attr) slog.Attr {
	a.Value = a.Value.Resolve()
	if a.Value.Kind() != slog.KindGroup {
		return a
	}
	if a.Key == "error" && len(a.Value.Group()) > 0 {
		return slog.Any("error", redactedErrorGroup{})
	}
	attrs := sanitizeGroups(a.Value.Group())
	a.Value = slog.GroupValue(attrs...)
	return a
}
func sanitizeGroups(attrs []slog.Attr) []slog.Attr {
	clean := make([]slog.Attr, len(attrs))
	for i, a := range attrs {
		clean[i] = sanitizeGroup(a)
	}
	return clean
}

type errorGroupHandler struct {
	next    slog.Handler
	discard bool
}

func (h errorGroupHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}
func (h errorGroupHandler) Handle(ctx context.Context, record slog.Record) error {
	clean := slog.NewRecord(record.Time, record.Level, record.Message, record.PC)
	if !h.discard {
		record.Attrs(func(a slog.Attr) bool { clean.AddAttrs(sanitizeGroup(a)); return true })
	}
	return h.next.Handle(ctx, clean)
}
func (h errorGroupHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if h.discard {
		return h
	}
	return errorGroupHandler{next: h.next.WithAttrs(sanitizeGroups(attrs))}
}
func (h errorGroupHandler) WithGroup(name string) slog.Handler {
	if h.discard || name == "error" {
		return errorGroupHandler{next: h.next, discard: true}
	}
	return errorGroupHandler{next: h.next.WithGroup(name)}
}
