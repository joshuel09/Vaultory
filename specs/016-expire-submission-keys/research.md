# Research and decisions

1. Existing `findBySubmissionKey` accepts created_at > database now minus window; cleanup uses <=, the inverse. Both use make_interval with duration seconds. No new retention setting.
2. Migration000006 already creates `collectible_submissions_created_idx(created_at)`; the existing primary key is(collector_id,submission_key). Reuse them rather than ship a redundant index. No schema change means no new migration is required.
3. Select/lock/delete in one statement. Oldest-first LIMIT bounds deletions; SKIP LOCKED defers busy candidates and overlapping workers. Return count only. No app-facing maintenance endpoint.
4. Validate window/limit positive. Do not reinterpret an invalid window as permission to delete all history.
5. Separate storage155, lifecycle156 and broader concurrency157. Existing deferred item remains until parent106 is actually complete. No ticker, dependency or frontend work.

Sources: issue106/155; migrations000006; Store.Add/findBySubmissionKey; SweepAbandonedImages; PurgeExpiredTrash. Decisions are implementation choices within the written scope, not approval of a new retention policy.
