package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestErrorContentNeverReachesJSON(t *testing.T) {
	const canary = "private-email-and-password-CANARY"
	for _, err := range []any{fmt.Errorf("connect postgres://%s", canary), fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "23505", Message: canary, Detail: canary}), canary} {
		var buf bytes.Buffer
		slog.New(JSONHandler(&buf)).Error("request failed", "error", err)
		got := buf.String()
		if strings.Contains(got, canary) {
			t.Fatalf("content escaped redaction: %s", got)
		}
		if !strings.Contains(got, "request failed") || !strings.Contains(got, "type") {
			t.Fatal("safe diagnostics missing")
		}
	}
}

func TestSQLStateSurvivesWithoutDetail(t *testing.T) {
	var buf bytes.Buffer
	slog.New(JSONHandler(&buf)).Error("write failed", "error", fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: "23505", Detail: "private content"}))
	var record map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &record); err != nil {
		t.Fatal(err)
	}
	var diagnostic map[string]string
	if err := json.Unmarshal(record["error"], &diagnostic); err != nil {
		t.Fatal(err)
	}
	if len(diagnostic) != 2 || diagnostic["type"] == "" || diagnostic["sqlstate"] != "23505" {
		t.Fatal("safe diagnostic object changed")
	}
	if !strings.Contains(buf.String(), `"sqlstate":"23505"`) || strings.Contains(buf.String(), "private content") {
		t.Fatal(buf.String())
	}
}

func TestErrorGroupsNeverExposeContent(t *testing.T) {
	for _, mode := range []string{"record", "bound", "scope", "nested"} {
		t.Run(mode, func(t *testing.T) {
			var output bytes.Buffer
			logger := slog.New(JSONHandler(&output))
			attr := slog.Group("error", "message", "private-group-canary", "nested", slog.GroupValue(slog.String("detail", "private-group-canary")))
			switch mode {
			case "record":
				logger.Error("operation failed", attr)
			case "bound":
				logger.With(attr).Error("operation failed")
			case "nested":
				logger.WithGroup("request").Error("operation failed", attr, "status", 500)
				if !strings.Contains(output.String(), `"status":500`) {
					t.Fatal("non-error field lost")
				}
			case "scope":
				logger.WithGroup("error").Error("operation failed", "message", "private-group-canary")
			}
			if strings.Contains(output.String(), "private-group-canary") {
				t.Fatal("structured error escaped redaction")
			}
			if !strings.Contains(output.String(), "operation failed") {
				t.Fatal("operation signal missing")
			}
		})
	}
}
