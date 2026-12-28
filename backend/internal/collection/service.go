// Package collection is Vaultory's application layer: the use cases a collector performs.
//
// It composes the domain, the store, and the image store. It holds no SQL and no HTTP — the
// domain decides what is valid, the store decides how it is written, and this package decides the
// order things happen in (Constitution Principle II).
package collection

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/joshuel09/vaultory/backend/internal/imagestore"
	"github.com/joshuel09/vaultory/backend/internal/store/postgres"
)

// Service carries the use cases.
type Service struct {
	store             *postgres.Store
	images            imagestore.Store
	idempotencyWindow time.Duration
	now               func() time.Time

	// Each activity type coalesces its work independently. Shutdown/tests drain
	// both bounded jobs through the shared background group.
	sweeping           atomic.Bool
	purgingSubmissions atomic.Bool
	background         sync.WaitGroup
	backgroundMu       sync.Mutex
	backgroundStopped  bool
}

func NewService(
	store *postgres.Store,
	images imagestore.Store,
	idempotencyWindow time.Duration,
) *Service {
	return &Service{
		store:             store,
		images:            images,
		idempotencyWindow: idempotencyWindow,
		now:               time.Now,
	}
}

// WaitForBackground returns once work the service started in the background has finished. Each
// piece is bounded (see sweepAfterUpload and purgeSubmissionsAfterAdd). Call after
// active request work has quiesced; this is a drain barrier, not a closed queue.
func (s *Service) WaitForBackground() { s.background.Wait() }

// SetClock replaces the clock. Tests use it so date rules are deterministic rather than dependent
// on when the suite happens to run.
func (s *Service) SetClock(now func() time.Time) { s.now = now }

// beginBackground registers work atomically with the final stop decision.
func (s *Service) beginBackground() bool {
	s.backgroundMu.Lock()
	defer s.backgroundMu.Unlock()
	if s.backgroundStopped {
		return false
	}
	s.background.Add(1)
	return true
}

// StopBackground closes registration before draining, including when a handler
// outlives HTTP shutdown's deadline. WaitForBackground remains reusable in tests.
func (s *Service) StopBackground() {
	s.backgroundMu.Lock()
	s.backgroundStopped = true
	s.backgroundMu.Unlock()
	s.background.Wait()
}
