package collection

import (
	"context"
	"log/slog"
	"time"

	"github.com/joshuel09/vaultory/backend/internal/logging"
)

const submissionPurgeBatch = 100
const submissionPurgeTimeout = time.Minute

// PurgeExpiredSubmissions runs one bounded batch using the same window as Add.
// Maintenance failure is diagnostic only; it cannot invalidate a committed save.
func (s *Service) PurgeExpiredSubmissions(ctx context.Context) int {
	ctx, cancel := context.WithTimeout(ctx, submissionPurgeTimeout)
	defer cancel()
	n, err := s.store.PurgeExpiredSubmissions(ctx, s.idempotencyWindow, submissionPurgeBatch)
	if err != nil {
		slog.ErrorContext(ctx, "could not purge expired submission keys", "error", err)
		return 0
	}
	if n > 0 {
		slog.InfoContext(ctx, "purged expired submission keys", "submissions", n)
	}
	return n
}

func (s *Service) purgeSubmissionsAfterAdd(ctx context.Context) {
	if !s.purgingSubmissions.CompareAndSwap(false, true) {
		return
	}
	if !s.beginBackground() {
		s.purgingSubmissions.Store(false)
		return
	}
	go logging.RunFatal(func() {
		defer s.background.Done()
		defer s.purgingSubmissions.Store(false)
		s.PurgeExpiredSubmissions(context.WithoutCancel(ctx))
	})
}
