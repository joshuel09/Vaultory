package httpapi

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/joshuel09/vaultory/backend/internal/logging"
)

func TestFailedListenerDoesNotLogConfiguredAddressOrReadiness(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&output)))
	defer slog.SetDefault(previous)
	err := ListenAndServe(&http.Server{Addr: "private-listener-canary"})
	if err == nil {
		t.Fatal("invalid address must fail")
	}
	slog.Error("startup failed", "error", err)
	if strings.Contains(output.String(), "private-listener-canary") {
		t.Fatal("configured address leaked")
	}
	if strings.Contains(output.String(), "vaultory-api listening") {
		t.Fatal("failed listener announced readiness")
	}
	if !strings.Contains(output.String(), "startup failed") {
		t.Fatal("safe failure signal missing")
	}
}

type listenerSignalBuffer struct {
	bytes.Buffer
	ready chan struct{}
}

func (b *listenerSignalBuffer) Write(p []byte) (int, error) {
	n, err := b.Buffer.Write(p)
	select {
	case b.ready <- struct{}{}:
	default:
	}
	return n, err
}
func TestListenerBindSignalAndShutdown(t *testing.T) {
	output := &listenerSignalBuffer{ready: make(chan struct{}, 1)}
	previous := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(output)))
	defer slog.SetDefault(previous)
	server := &http.Server{Addr: "127.0.0.1:0"}
	defer server.Close()
	done := make(chan error, 1)
	go func() { done <- ListenAndServe(server) }()
	select {
	case <-output.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("listener did not bind")
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatal("shutdown behavior changed")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("listener did not stop")
	}
	if !strings.Contains(output.String(), "vaultory-api listening") || strings.Contains(output.String(), "127.0.0.1") || strings.Contains(output.String(), `"addr"`) {
		t.Fatal("bind diagnostic missing or contains configured address")
	}
}
