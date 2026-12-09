package logging

import (
	"bytes"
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
	if !strings.Contains(buf.String(), `"sqlstate":"23505"`) || strings.Contains(buf.String(), "private content") {
		t.Fatal(buf.String())
	}
}
