package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/joshuel09/vaultory/backend/internal/collection"
	"github.com/joshuel09/vaultory/backend/internal/identity"
	"github.com/joshuel09/vaultory/backend/internal/origin"
)

// Server wires the transport to the application services.
type Server struct {
	service  *collection.Service
	resolver identity.Resolver
	trusted  origin.Set
}

func NewServer(service *collection.Service, resolver identity.Resolver, trusted origin.Set) (*Server, error) {
	if !trusted.Configured() {
		return nil, errors.New("trusted origins are required")
	}
	return &Server{service: service, resolver: resolver, trusted: trusted}, nil
}

// Routes returns the handler for the whole API.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	// The operations in contracts/openapi.yaml, and nothing else.
	//
	// Reading one collectible arrived with feature 006: the edit screen has to be filled from
	// somewhere, and the gallery's page response is not it. The representation is the same either
	// way, so there is no detail shape that can drift from the list shape.
	mux.Handle("POST /api/collectibles", s.requireCollector(s.handleAddCollectible))
	mux.Handle("GET /api/collectibles", s.requireCollector(s.handleListCollectibles))
	// Registered before the parameterised route for readability; Go's ServeMux prefers the more
	// specific pattern regardless, so "statistics" is never taken for a collectible identifier.
	mux.Handle("GET /api/collectibles/statistics", s.requireCollector(s.handleCollectionStatistics))
	mux.Handle("GET /api/collectibles/{collectibleId}", s.requireCollector(s.handleGetCollectible))
	mux.Handle("PUT /api/collectibles/{collectibleId}", s.requireCollector(s.handleEditCollectible))
	mux.Handle("DELETE /api/collectibles/{collectibleId}", s.requireCollector(s.handleDeleteCollectible))
	mux.Handle("GET /api/trash", s.requireCollector(s.handleListTrash))
	mux.Handle("POST /api/trash/{collectibleId}/restore", s.requireCollector(s.handleRestoreFromTrash))
	mux.Handle("DELETE /api/trash/{collectibleId}", s.requireCollector(s.handleDeletePermanently))
	mux.Handle("POST /api/images", s.requireCollector(s.handleUploadImage))
	mux.Handle("GET /api/images/{imageId}/rendition", s.requireCollector(s.handleGetRendition))

	return requestLogger(securityHeaders(originProtection(s.trusted, mux)))
}

// collectorHandler is a handler that has already had its collector resolved.
type collectorHandler func(w http.ResponseWriter, r *http.Request, collector identity.CollectorID)

// requireCollector resolves the acting collector before the handler runs, and refuses the request
// if it cannot.
//
// Every API route goes through this. It is the only place identity is established, and it consults
// only the resolver — never a header, query parameter, or body field the client controls
// (FR-028). An unresolvable collector yields 401 and no collection content (FR-029).
func (s *Server) requireCollector(h collectorHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := s.resolver.Resolve(r)
		if err != nil {
			WriteUnauthenticated(w)
			return
		}
		ctx := identity.WithCollector(r.Context(), id)
		h(w, r.WithContext(ctx), id)
	})
}

// requestLogger records the shape of each request. It deliberately logs no request body, no query
// values, and no collector-supplied content: a log that echoes what a collector typed is a log
// that leaks their collection.
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request",
			"method", requestLogMethod(r),
			"route", r.Pattern,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status  int
	written bool
}

func (r *statusRecorder) WriteHeader(code int) {
	if !r.written {
		r.status = code
		r.written = true
	}
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	r.written = true
	return r.ResponseWriter.Write(b)
}

// Unknown method tokens are client-controlled and may contain private text.
func requestLogMethod(r *http.Request) string {
	switch r.Method {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return r.Method
	default:
		return "OTHER"
	}
}
