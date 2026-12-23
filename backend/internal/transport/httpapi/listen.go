package httpapi

import (
	"log/slog"
	"net"
	"net/http"
)

// ListenAndServe records a successful bind without exposing configured text.
func ListenAndServe(server *http.Server) error {
	addr := server.Addr
	if addr == "" {
		addr = ":http"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	slog.Info("vaultory-api listening")
	return server.Serve(listener)
}
