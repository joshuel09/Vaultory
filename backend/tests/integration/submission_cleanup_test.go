//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joshuel09/vaultory/backend/internal/collection"
	"github.com/joshuel09/vaultory/backend/internal/store/postgres"
)

func cleanupFixture(t *testing.T, svc *collection.Service, collector uuid.UUID, key string) uuid.UUID {
	t.Helper()
	r, violations, err := svc.Add(context.Background(), collector, draft(key, "Cleanup fixture"))
	if err != nil || len(violations) != 0 {
		t.Fatalf("seed cleanup fixture: %v", err)
	}
	svc.WaitForBackground()
	return r.Row.Collectible.ID
}

func ageSubmission(t *testing.T, collector uuid.UUID, key string, hours int) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `UPDATE collectible_submissions SET created_at = now() - make_interval(hours => $3) WHERE collector_id=$1 AND submission_key=$2`, collector, key, hours); err != nil {
		t.Fatal(err)
	}
}

func TestSubmissionCleanupPreservesLiveKeysAndParentData(t *testing.T) {
	s, svc := freshStore(t)
	ctx := context.Background()
	a := cleanupFixture(t, svc, collectorA, "live")
	b := cleanupFixture(t, svc, collectorB, "live")
	for i, key := range []string{"oldest", "older", "old", "expired"} {
		collector := collectorA
		if i%2 == 1 {
			collector = collectorB
		}
		cleanupFixture(t, svc, collector, key)
	}
	for i, key := range []string{"oldest", "older", "old", "expired"} {
		collector := collectorA
		if i%2 == 1 {
			collector = collectorB
		}
		ageSubmission(t, collector, key, 72-i)
	}
	img, err := s.InsertImage(ctx, postgres.Image{ID: uuid.New(), CollectorID: collectorA, OriginalKey: "cleanup-original", RenditionKey: "cleanup-rendition", ContentType: "image/jpeg", ByteSize: 1, Width: 1, Height: 1})
	if err != nil {
		t.Fatal(err)
	}
	var audits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events`).Scan(&audits); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{2, 2, 0} {
		n, err := s.PurgeExpiredSubmissions(ctx, 24*time.Hour, 2)
		if err != nil || n != want {
			t.Fatalf("batch%d: count%d want%d: %v", i, n, want, err)
		}
		if i == 0 {
			var remaining int
			if err := pool.QueryRow(ctx, `SELECT count(*) FROM collectible_submissions WHERE submission_key IN ('oldest','older')`).Scan(&remaining); err != nil || remaining != 0 {
				t.Fatalf("oldest candidates remained: %d, %v", remaining, err)
			}
		}
	}
	var keys, collectibles, afterAudits int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM collectible_submissions), (SELECT count(*) FROM collectibles), (SELECT count(*) FROM audit_events)`).Scan(&keys, &collectibles, &afterAudits); err != nil {
		t.Fatal(err)
	}
	if keys != 2 || collectibles != 6 || afterAudits != audits {
		t.Fatalf("parent/live data changed: keys%d collectibles%d audits%d/%d", keys, collectibles, afterAudits, audits)
	}
	if _, err := s.GetImage(ctx, collectorA, img.ID); err != nil {
		t.Fatal("cleanup removed an image")
	}
	for _, c := range []struct{ collector, id uuid.UUID }{{collectorA, a}, {collectorB, b}} {
		r, v, err := svc.Add(ctx, c.collector, draft("live", "Cleanup fixture"))
		if err != nil || len(v) != 0 || !r.Existing || r.Row.Collectible.ID != c.id {
			t.Fatalf("live collector-local retry changed: %v", err)
		}
	}
}

func TestSubmissionCleanupSkipsLockedCandidates(t *testing.T) {
	s, svc := freshStore(t)
	ctx := context.Background()
	for _, key := range []string{"locked", "available"} {
		cleanupFixture(t, svc, collectorA, key)
	}
	for i, key := range []string{"locked", "available"} {
		ageSubmission(t, collectorA, key, 72-i)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM collectible_submissions WHERE collector_id=$1 AND submission_key='locked' FOR UPDATE`, collectorA); err != nil {
		t.Fatal(err)
	}
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if n, err := s.PurgeExpiredSubmissions(bounded, 24*time.Hour, 1); err != nil || n != 1 {
		t.Fatalf("busy oldest candidate blocked cleanup: count%d, %v", n, err)
	}
	var locked bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM collectible_submissions WHERE collector_id=$1 AND submission_key='locked')`, collectorA).Scan(&locked); err != nil || !locked {
		t.Fatalf("locked candidate disappeared: %v", err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PurgeExpiredSubmissions(ctx, 24*time.Hour, 1); err != nil || n != 1 {
		t.Fatalf("deferred candidate not reclaimed: count%d, %v", n, err)
	}
}

func TestSubmissionCleanupCanceledContext(t *testing.T) {
	s, svc := freshStore(t)
	cleanupFixture(t, svc, collectorA, "expired")
	ageSubmission(t, collectorA, "expired", 48)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if n, err := s.PurgeExpiredSubmissions(ctx, 24*time.Hour, 20); err == nil || n != 0 {
		t.Fatalf("canceled operation: count%d, %v", n, err)
	}
	if n, err := s.PurgeExpiredSubmissions(context.Background(), 24*time.Hour, 20); err != nil || n != 1 {
		t.Fatalf("cancellation changed fixture: count%d, %v", n, err)
	}
}

// Capture the Store's actual statement, not a separately maintained EXPLAIN approximation.
type cleanupQueryCapture struct {
	once sync.Once
	sql  string
	args []any
}

func (c *cleanupQueryCapture) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	if strings.Contains(d.SQL, "DELETE FROM collectible_submissions") {
		c.once.Do(func() { c.sql = d.SQL; c.args = append([]any(nil), d.Args...) })
	}
	return ctx
}
func (*cleanupQueryCapture) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestSubmissionCleanupIndexedWork(t *testing.T) {
	_, svc := freshStore(t)
	ctx := context.Background()
	id := cleanupFixture(t, svc, collectorA, "base")
	if _, err := pool.Exec(ctx, `INSERT INTO collectible_submissions(collector_id,submission_key,collectible_id) SELECT $1, 'live-'||n, $2 FROM generate_series(1,50000) n`, collectorA, id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO collectible_submissions(collector_id,submission_key,collectible_id,created_at) SELECT $1, 'expired-'||n, $2, now()-interval '48 hours' FROM generate_series(1,8) n`, collectorA, id); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ANALYZE collectible_submissions`); err != nil {
		t.Fatal(err)
	}
	capture := &cleanupQueryCapture{}
	cfg := pool.Config()
	cfg.ConnConfig.Tracer = capture
	traced, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer traced.Close()
	s := postgres.NewStore(traced)
	if n, err := s.PurgeExpiredSubmissions(ctx, 24*time.Hour, 3); err != nil || n != 3 {
		t.Fatalf("capture cleanup: count%d, %v", n, err)
	}
	if capture.sql == "" {
		t.Fatal("actual cleanup SQL was not captured")
	}
	for _, empty := range []bool{false, true} {
		if empty {
			if _, err := s.PurgeExpiredSubmissions(ctx, 24*time.Hour, 100); err != nil {
				t.Fatal(err)
			}
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var raw []byte
		err = tx.QueryRow(ctx, "EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) "+capture.sql, capture.args...).Scan(&raw)
		_ = tx.Rollback(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var plans []struct{ Plan map[string]any }
		if err := json.Unmarshal(raw, &plans); err != nil || len(plans) != 1 {
			t.Fatalf("decode plan: %v", err)
		}
		found := false
		var selected float64
		var visit func(map[string]any)
		visit = func(node map[string]any) {
			if node["Relation Name"] == "collectible_submissions" && node["Node Type"] == "Seq Scan" {
				t.Error("cleanup scanned live submission history")
			}
			if node["Index Name"] == "collectible_submissions_created_idx" {
				found = true
				selected, _ = node["Actual Rows"].(float64)
			}
			if children, ok := node["Plans"].([]any); ok {
				for _, child := range children {
					visit(child.(map[string]any))
				}
			}
		}
		visit(plans[0].Plan)
		if !found {
			t.Fatal("natural cleanup plan did not use the existing time index")
		}
		want := float64(3)
		if empty {
			want = 0
		}
		if selected != want {
			t.Errorf("indexed selection returned%g rows, want%g", selected, want)
		}
		t.Logf("live keys50001, empty=%t: created_at index selected%g rows; no submission sequential scan", empty, selected)
	}
	// Freeze database now() in a transaction to test the exact cutoff rather than
	// relying on sleeps between aging a row and running cleanup.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE collectible_submissions
		SET created_at = now() - interval '24 hours'
		  + CASE WHEN submission_key='live-2' THEN interval '1 microsecond' ELSE interval '0' END
		WHERE collector_id=$1 AND submission_key IN ('live-1','live-2')`, collectorA); err != nil {
		t.Fatal(err)
	}
	tag, err := tx.Exec(ctx, capture.sql, capture.args...)
	if err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("exact cutoff: removed%d, want1: %v", tag.RowsAffected(), err)
	}
	var retained bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM collectible_submissions WHERE collector_id=$1 AND submission_key='live-2')`, collectorA).Scan(&retained); err != nil || !retained {
		t.Fatalf("one-microsecond live key was not preserved: %v", err)
	}
}
