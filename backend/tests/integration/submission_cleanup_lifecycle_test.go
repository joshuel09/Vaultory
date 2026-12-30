//go:build integration

package integration

import (
	"bufio"
	"bytes"
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joshuel09/vaultory/backend/internal/collection"
	"github.com/joshuel09/vaultory/backend/internal/logging"
	"github.com/joshuel09/vaultory/backend/internal/store/postgres"
)

func lifecycleBacklog(t *testing.T, count int) {
	t.Helper()
	_, svc := freshStore(t)
	id := cleanupFixture(t, svc, collectorA, "lifecycle-seed")
	if _, err := pool.Exec(context.Background(), `INSERT INTO collectible_submissions(collector_id,submission_key,collectible_id,created_at)
		SELECT $1, 'lifecycle-old-'||n, $2, now()-interval '8 hours' FROM generate_series(1,$3::integer) n`, collectorA, id, count); err != nil {
		t.Fatal(err)
	}
}

func lifecycleExpired(t *testing.T) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), `SELECT count(*) FROM collectible_submissions WHERE created_at <= now()-interval '6 hours'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

type submissionLifecycleTrace struct {
	calls   atomic.Int64
	started chan context.Context
	release chan struct{}
	once    sync.Once
}

func (tr *submissionLifecycleTrace) unblock() { tr.once.Do(func() { close(tr.release) }) }
func (tr *submissionLifecycleTrace) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	if strings.Contains(d.SQL, "DELETE FROM collectible_submissions") {
		tr.calls.Add(1)
		tr.started <- ctx
		select {
		case <-tr.release:
		case <-ctx.Done():
		}
	}
	return ctx
}
func (*submissionLifecycleTrace) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func tracedSubmissionService(t *testing.T) (*collection.Service, *submissionLifecycleTrace) {
	t.Helper()
	tr := &submissionLifecycleTrace{started: make(chan context.Context, 8), release: make(chan struct{})}
	cfg := pool.Config()
	cfg.ConnConfig.Tracer = tr
	db, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	svc := collection.NewService(postgres.NewStore(db), nil, 6*time.Hour)
	t.Cleanup(svc.StopBackground)
	t.Cleanup(tr.unblock) // release before the drain/pool cleanup, including failed assertions
	return svc, tr
}

func lifecycleLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(logging.JSONHandler(&output)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &output
}

func TestSubmissionLifecycleCoalescesAndDrainsAfterCommittedAdds(t *testing.T) {
	lifecycleBacklog(t, 105)
	output := lifecycleLogs(t)
	svc, tr := tracedSubmissionService(t)
	type marker struct{}
	request, cancel := context.WithCancel(context.WithValue(context.Background(), marker{}, "preserved"))
	defer cancel()
	saved := make(chan bool, 1)
	go func() {
		_, v, err := svc.Add(request, collectorA, draft("lifecycle-new", "Fixture"))
		saved <- err == nil && len(v) == 0
	}()
	select {
	case ok := <-saved:
		if !ok {
			t.Fatal("save failed")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("save waited for maintenance")
	}
	var job context.Context
	select {
	case job = <-tr.started:
	case <-time.After(2 * time.Second):
		t.Fatal("committed add did not start cleanup")
	}
	cancel()
	if job.Err() != nil || job.Value(marker{}) != "preserved" {
		t.Fatal("background context lost values or retained request cancellation")
	}
	deadline, ok := job.Deadline()
	if !ok || time.Until(deadline) <= 0 || time.Until(deadline) > time.Minute {
		t.Fatal("maintenance deadline is not bounded")
	}
	for _, key := range []string{"lifecycle-second", "lifecycle-third"} {
		if _, v, err := svc.Add(context.Background(), collectorA, draft(key, "Fixture")); err != nil || len(v) != 0 {
			t.Fatal("overlapping save failed")
		}
	}
	drained := make(chan struct{})
	waiting := make(chan struct{})
	go func() { close(waiting); svc.WaitForBackground(); close(drained) }()
	<-waiting
	select {
	case <-drained:
		t.Fatal("background drain returned while cleanup was blocked")
	case <-time.After(25 * time.Millisecond):
	}
	tr.unblock()
	select {
	case <-drained:
	case <-time.After(2 * time.Second):
		t.Fatal("background drain did not finish")
	}
	if tr.calls.Load() != 1 || lifecycleExpired(t) != 5 {
		t.Fatal("overlapping adds were not coalesced into one100-row batch")
	}
	if !strings.Contains(output.String(), `"submissions":100`) {
		t.Fatal("positive cleanup count was not recorded")
	}
	// Neither refused work nor replay creates submission metadata or another job.
	if _, v, err := svc.Add(context.Background(), collectorA, draft("lifecycle-invalid", "")); err != nil || len(v) == 0 {
		t.Fatal("invalid draft was not refused")
	}
	r, v, err := svc.Add(context.Background(), collectorA, draft("lifecycle-new", "Fixture"))
	if err != nil || len(v) != 0 || !r.Existing {
		t.Fatal("live replay changed")
	}
	svc.WaitForBackground()
	if tr.calls.Load() != 1 {
		t.Fatal("refusal/replay started maintenance")
	}
	if _, v, err := svc.Add(context.Background(), collectorA, draft("lifecycle-next", "Fixture")); err != nil || len(v) != 0 {
		t.Fatal("later save failed")
	}
	svc.WaitForBackground()
	if tr.calls.Load() != 2 || lifecycleExpired(t) != 0 {
		t.Fatal("gate was not released for later activity")
	}
}

func TestSubmissionLifecycleFailureCannotFailCommittedAdd(t *testing.T) {
	lifecycleBacklog(t, 1)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `CREATE FUNCTION test_submission_cleanup_fail() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'private-lifecycle-canary'; END $$;
		CREATE TRIGGER test_submission_cleanup_fail BEFORE DELETE ON collectible_submissions FOR EACH ROW EXECUTE FUNCTION test_submission_cleanup_fail()`)
	if err != nil {
		t.Fatal("install cleanup failure fixture")
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DROP TRIGGER IF EXISTS test_submission_cleanup_fail ON collectible_submissions; DROP FUNCTION IF EXISTS test_submission_cleanup_fail()`)
	})
	output := lifecycleLogs(t)
	svc, tr := tracedSubmissionService(t)
	tr.unblock()
	r, v, err := svc.Add(ctx, collectorA, draft("private-lifecycle-key", "private-lifecycle-title"))
	if err != nil || len(v) != 0 {
		t.Fatal("maintenance failure changed committed save result")
	}
	svc.WaitForBackground()
	if tr.calls.Load() != 1 || lifecycleExpired(t) != 1 {
		t.Fatal("failure fixture did not run or changed expired data")
	}
	if _, err := postgres.NewStore(pool).Get(ctx, collectorA, r.Row.Collectible.ID); err != nil {
		t.Fatal("committed collectible was lost")
	}
	text := output.String()
	if !strings.Contains(text, "could not purge expired submission keys") || !strings.Contains(text, `"sqlstate":"P0001"`) {
		t.Fatal("safe maintenance failure diagnostic missing")
	}
	if strings.Contains(text, "private-lifecycle") {
		t.Fatal("maintenance logged private error or collector content")
	}
}

func TestSubmissionLifecycleFinalStopRejectsLateMaintenance(t *testing.T) {
	lifecycleBacklog(t, 0)
	svc, tr := tracedSubmissionService(t)
	if _, v, err := svc.Add(context.Background(), collectorA, draft("before-stop", "Fixture")); err != nil || len(v) != 0 {
		t.Fatal("save before final stop failed")
	}
	select {
	case <-tr.started:
	case <-time.After(2 * time.Second):
		t.Fatal("cleanup did not start")
	}
	stopped := make(chan struct{})
	go func() { svc.StopBackground(); close(stopped) }()
	select {
	case <-stopped:
		t.Fatal("final stop did not drain running work")
	case <-time.After(25 * time.Millisecond):
	}
	tr.unblock()
	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("final stop did not finish")
	}
	if _, v, err := svc.Add(context.Background(), collectorA, draft("after-stop", "Fixture")); err != nil || len(v) != 0 {
		t.Fatal("final stop changed the late save result")
	}
	svc.WaitForBackground()
	if tr.calls.Load() != 1 {
		t.Fatal("late handler registered maintenance after final drain")
	}
}

func TestSubmissionLifecycleStartupRunsOneConfiguredBatch(t *testing.T) {
	lifecycleBacklog(t, 105)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	binary := filepath.Join(t.TempDir(), "vaultory-api")
	if err := exec.CommandContext(ctx, "go", "build", "-o", binary, "../../cmd/vaultory-api").Run(); err != nil {
		t.Fatal("build startup fixture")
	}
	cmd := exec.CommandContext(ctx, binary)
	for _, value := range os.Environ() {
		if !strings.HasPrefix(value, "VAULTORY_") {
			cmd.Env = append(cmd.Env, value)
		}
	}
	cmd.Env = append(cmd.Env, "VAULTORY_DATABASE_URL="+os.Getenv("VAULTORY_TEST_DATABASE_URL"), "VAULTORY_SESSION_SECRET=fixture-only-not-a-real-secret-for-startup", "VAULTORY_IDEMPOTENCY_WINDOW=6h", "VAULTORY_TRUSTED_ORIGINS=http://vaultory.test", "VAULTORY_LISTEN_ADDR=127.0.0.1:0", "VAULTORY_IMAGE_STORE=filesystem", "VAULTORY_IMAGE_STORE_PATH="+t.TempDir())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal("start fixture")
	}
	waited := false
	defer func() {
		if !waited {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	ready := make(chan bool, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			if strings.Contains(scanner.Text(), "vaultory-api listening") {
				ready <- true
				return
			}
		}
		ready <- false
	}()
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("startup did not reach listener")
		}
	case <-ctx.Done():
		t.Fatal("startup fixture exceeded deadline")
	}
	if lifecycleExpired(t) != 5 {
		t.Fatal("startup did not run one100-row batch with the configured6-hour window")
	}
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatal("stop startup fixture")
	}
	err = cmd.Wait()
	waited = true
	if err != nil {
		t.Fatal("startup fixture did not shut down cleanly")
	}
}
