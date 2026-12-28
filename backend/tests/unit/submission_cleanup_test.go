package unit

import (
	"context"
	"testing"
	"time"

	"github.com/joshuel09/vaultory/backend/internal/store/postgres"
)

func TestSubmissionCleanupRejectsNonpositiveArguments(t *testing.T) {
	for _, c := range []struct {
		window time.Duration
		limit  int
	}{
		{0, 20}, {-time.Hour, 20}, {time.Hour, 0}, {time.Hour, -1},
	} {
		n, err := postgres.NewStore(nil).PurgeExpiredSubmissions(context.Background(), c.window, c.limit)
		if err == nil || n != 0 {
			t.Fatalf("invalid cleanup arguments: count%d, error%v", n, err)
		}
	}
}
