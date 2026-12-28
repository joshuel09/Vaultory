# Data model

Existing collectible_submissions rows contain collector_id, submission_key, collectible_id and created_at. Composite primary key enforces collector-local retry uniqueness. created_at is indexed. Foreign keys point to collector/collectible and cascade when parents are deleted; deleting submission metadata does not delete parents.

No schema changes. The operation removes expired metadata only. Eligible: created_at <= database statement now minus the positive configured window; newer entries remain live. Concurrent workers lock selected rows and skip already busy rows. Count means committed deletions in this invocation, not candidate count.
