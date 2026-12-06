package httpapi

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/joshuel09/vaultory/backend/internal/logging"
)

func TestRequestLogsDoNotEchoClientContent(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&output)))
	defer slog.SetDefault(previous)
	request := httptest.NewRequest("PRIVATECANARY", "http://example.test/private-email-canary?password=secret-canary", nil)
	handler := requestLogger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteInternal(w, r, fmt.Errorf("password=secret-canary email=private-email-canary"))
	}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	for _, value := range []string{"PRIVATECANARY", "private-email-canary", "secret-canary"} {
		if strings.Contains(output.String(), value) {
			t.Fatalf("private text leaked: %s", output.String())
		}
	}
	if response.Code != 500 || !strings.Contains(output.String(), `"method":"OTHER"`) {
		t.Fatalf("unexpected response/log: %d %s", response.Code, output.String())
	}
}
