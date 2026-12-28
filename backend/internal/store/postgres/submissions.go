package postgres

import (
	"context"
	"fmt"
	"time"
)

// PurgeExpiredSubmissions removes at most limit expired retry records, never their
// collectibles. This is global maintenance; no collector data is returned.
func (s *Store) PurgeExpiredSubmissions(ctx context.Context, window time.Duration, limit int) (int, error) {
	if window <= 0 || limit <= 0 {
		return 0, fmt.Errorf("submission cleanup window and limit must be positive")
	}
	// Inverse of findBySubmissionKey's strict > comparison, using the same clock
	// and duration conversion. Busy candidates are deferred to another invocation.
	tag, err := s.pool.Exec(ctx, `
		WITH expired AS (
			SELECT collector_id, submission_key
			FROM collectible_submissions
			WHERE created_at <= now() - make_interval(secs => $1)
			ORDER BY created_at
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		)
		DELETE FROM collectible_submissions AS s
		USING expired AS e
		WHERE s.collector_id = e.collector_id
		  AND s.submission_key = e.submission_key`, window.Seconds(), limit)
	if err != nil {
		return 0, fmt.Errorf("purge expired submission keys: %w", err)
	}
	return int(tag.RowsAffected()), nil
}
