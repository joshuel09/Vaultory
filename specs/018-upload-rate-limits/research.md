# Decisions resolved before implementation147

- Use durable admission ledger, not successful image counts: invalid content and lost responses still consume attempts. No instance-local limiter.
- Lock existing collector row with NO KEY UPDATE: first-use safety without speculative counter creation; narrower than FOR UPDATE for FK interactions. New reservation commits before multipart parsing.
- Capture database clock and active-row aggregation in one statement after acquiring the lock, using a fresh read-committed snapshot. Separate clock/count statements could race with expiry cleanup; transaction-start now() could be stale after waiting.
- No retry on admission commit error and no refund.503 is static/private-free even for uncertain outcomes. Do not reuse WriteInternal with an unsanitized driver cause here.
- Reuse coalesced bounded maintenance/startup and existing shutdown registration gate. Global expired cleanup handles inactive collectors without a new daemon.
- Fixed test time is confined to an unexported storage helper in the same package; exported API always supplies nil for database clock. This enables exact-boundary/race observations without a production clock setting.
- Keep new UI/error-header behavior in148. Parent103/deferred completion awaits that evidence. No external source or production secret/traffic inspection needed; choices follow018 policy and existing code patterns.
