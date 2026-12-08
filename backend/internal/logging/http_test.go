package logging

import (
	"bytes"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPPanicDiagnosticOmitsPrivateContent(t *testing.T) {
	const canary = "private-collector@example.test-password-canary"
	var output bytes.Buffer
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic(canary)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	server.Config.ErrorLog = HTTPErrorLogger(slog.New(JSONHandler(&output)))
	server.Start()
	defer server.Close()
	client := server.Client()
	client.Timeout = 3 * time.Second
	response, err := client.Get(server.URL + "/panic")
	if response != nil {
		response.Body.Close()
	}
	if err == nil {
		t.Fatal("panic must still abort the response")
	}
	response, err = client.Get(server.URL + "/healthy")
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatal("server did not survive handler panic")
	}
	server.Close()
	got := output.String()
	if strings.Contains(got, canary) || strings.Contains(got, "127.0.0.1") || strings.Contains(got, "goroutine") {
		t.Fatal("HTTP diagnostic leaked panic content, address or stack")
	}
	if !strings.Contains(got, "HTTP server diagnostic") {
		t.Fatal("safe diagnostic missing")
	}
}
