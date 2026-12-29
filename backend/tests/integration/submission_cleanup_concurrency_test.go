//go:build integration

package integration

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joshuel09/vaultory/backend/internal/store/postgres"
)

type submissionRetryResult struct {
	collector uuid.UUID
	id        uuid.UUID
	existing  bool
	failed    bool
}

func TestSubmissionConcurrencyLiveRetriesDuringLockedCleanup(t *testing.T) {
	store, svc := freshStore(t)
	ctx := context.Background()
	original := map[uuid.UUID]uuid.UUID{
		collectorA: cleanupFixture(t, svc, collectorA, "live-race"),
		collectorB: cleanupFixture(t, svc, collectorB, "live-race"),
	}
	capture := &cleanupQueryCapture{}
	cfg := pool.Config()
	cfg.ConnConfig.Tracer = capture
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if n, err := postgres.NewStore(db).PurgeExpiredSubmissions(ctx, 24*time.Hour, 2); err != nil || n != 0 {
		t.Fatal("cleanup changed live metadata before concurrency setup")
	}
	if capture.sql == "" {
		t.Fatal("actual cleanup SQL was not captured")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO collectible_submissions(collector_id,submission_key,collectible_id,created_at)
		SELECT $1, 'concurrent-expired-'||n, $2, now()-interval '48 hours' FROM generate_series(1,6) n`, collectorA, original[collectorA]); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	held, err := tx.Exec(ctx, capture.sql, capture.args...)
	if err != nil || held.RowsAffected() != 2 {
		t.Fatal("could not hold actual cleanup before commit")
	}

	work, cancel := context.WithTimeout(ctx, 5*time.Second)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	start := make(chan struct{})
	retries := make(chan submissionRetryResult, 8)
	for i := 0; i < 8; i++ {
		collector := collectorA
		if i%2 != 0 {
			collector = collectorB
		}
		workers.Add(1)
		go func(collector uuid.UUID) {
			defer workers.Done()
			<-start
			r, v, err := svc.Add(work, collector, draft("live-race", "Retry must retain original"))
			retries <- submissionRetryResult{collector, r.Row.Collectible.ID, r.Existing, err != nil || len(v) != 0 || r.Row.Collectible.Name != "Cleanup fixture"}
		}(collector)
	}
	type cleanupResult struct {
		count  int
		failed bool
	}
	cleanups := make(chan cleanupResult, 2)
	for i := 0; i < 2; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			n, err := store.PurgeExpiredSubmissions(work, 24*time.Hour, 2)
			cleanups <- cleanupResult{n, err != nil}
		}()
	}
	close(start)
	for i := 0; i < 8; i++ {
		r := <-retries
		if r.failed || !r.existing || r.id != original[r.collector] {
			t.Fatal("live retry changed or duplicated the collector's original result")
		}
	}
	removed := int(held.RowsAffected())
	for i := 0; i < 2; i++ {
		r := <-cleanups
		if r.failed || r.count != 2 {
			t.Fatal("concurrent cleanup blocked on reserved candidates or exceeded its batch")
		}
		removed += r.count
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var keys, collectibles int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM collectible_submissions), (SELECT count(*) FROM collectibles)`).Scan(&keys, &collectibles); err != nil {
		t.Fatal(err)
	}
	if removed != 6 || keys != 2 || collectibles != 2 {
		t.Fatal("overlapping cleanup counts or live collection state changed")
	}
	t.Log("held2 expired rows;8 collector-local live retries and2 additional bounded cleanups completed before held commit;6 removals total,2 originals preserved")
}

type submissionInsertBarrier struct {
	reached chan struct{}
	release chan struct{}
	once    sync.Once
}

func (b *submissionInsertBarrier) unblock() { b.once.Do(func() { close(b.release) }) }
func (b *submissionInsertBarrier) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	if strings.Contains(d.SQL, "INSERT INTO collectible_submissions") {
		b.reached <- struct{}{}
		select {
		case <-b.release:
		case <-ctx.Done():
		}
	}
	return ctx
}
func (*submissionInsertBarrier) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestSubmissionConcurrencyReusesReclaimedKeyOnce(t *testing.T) {
	store, seed := freshStore(t)
	ctx := context.Background()
	old := cleanupFixture(t, seed, collectorA, "reclaimed-race")
	other := cleanupFixture(t, seed, collectorB, "reclaimed-race")
	ageSubmission(t, collectorA, "reclaimed-race", 48)
	if n, err := store.PurgeExpiredSubmissions(ctx, 24*time.Hour, 1); err != nil || n != 1 {
		t.Fatal("expired metadata was not reclaimed")
	}
	barrier := &submissionInsertBarrier{reached: make(chan struct{}, 8), release: make(chan struct{})}
	cfg := pool.Config()
	cfg.MaxConns = 4
	cfg.ConnConfig.Tracer = barrier
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	_, svc := serviceForPool(t, db)
	t.Cleanup(barrier.unblock)
	work, cancel := context.WithTimeout(ctx, 5*time.Second)
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait() }()
	results := make(chan submissionRetryResult, 8)
	for i := 0; i < 8; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			r, v, err := svc.Add(work, collectorA, draft("reclaimed-race", "New generation"))
			results <- submissionRetryResult{collectorA, r.Row.Collectible.ID, r.Existing, err != nil || len(v) != 0}
		}()
	}
	// Two independent transactions have passed lookup and reached the record INSERT.
	for i := 0; i < 2; i++ {
		select {
		case <-barrier.reached:
		case <-work.Done():
			t.Fatal("competing adds did not overlap at submission insertion")
		}
	}
	if n, err := store.PurgeExpiredSubmissions(work, 24*time.Hour, 2); err != nil || n != 0 {
		t.Fatal("cleanup interfered with live key generations")
	}
	barrier.unblock()
	var next uuid.UUID
	created := 0
	for i := 0; i < 8; i++ {
		r := <-results
		if r.failed || r.id == uuid.Nil || r.id == old {
			t.Fatal("reclaimed-key add failed or reused the old collectible")
		}
		if next == uuid.Nil {
			next = r.id
		}
		if r.id != next {
			t.Fatal("competing reclaimed-key adds created more than one new collectible")
		}
		if !r.existing {
			created++
		}
	}
	svc.WaitForBackground()
	if created != 1 {
		t.Fatal("reclaimed key did not have exactly one successful creator")
	}
	if r, err := store.Get(ctx, collectorA, old); err != nil || r.Collectible.Name != "Cleanup fixture" {
		t.Fatal("old collectible was modified or deleted")
	}
	r, v, err := seed.Add(ctx, collectorB, draft("reclaimed-race", "Other collector retry"))
	if err != nil || len(v) != 0 || !r.Existing || r.Row.Collectible.ID != other || r.Row.Collectible.Name != "Cleanup fixture" {
		t.Fatal("another collector's same-spelling live key changed")
	}
	var keys, collectibles int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM collectible_submissions), (SELECT count(*) FROM collectibles)`).Scan(&keys, &collectibles); err != nil {
		t.Fatal(err)
	}
	if keys != 2 || collectibles != 3 {
		t.Fatal("key reuse changed generation or collector-local counts")
	}
	t.Log("8 competing adds, at least2 overlapping insert transactions:1 new generation,7 replays; old collectible and other collector preserved")
}
