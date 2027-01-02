# Admission state

upload_admissions: bigint identity primary key; collector_id UUID NOT NULL referencing collectors(id) ON DELETE CASCADE; admitted_at timestamptz NOT NULL. Index(collector_id,admitted_at) serves active count/min; index(admitted_at,id) serves bounded global expiry. No image/file/client data or success flag. Migration down removes only new bookkeeping/indexes through table deletion.

Transitions: verified request → lock collector → decide at shared DB time → insert+commit (spent until <= decision-window), or read-only quota refusal. Parsing/storage/response failure never deletes an admission. Uncertain commit refuses content processing and leaves durable truth untouched. Expired rows may be reclaimed; images/collectibles/audits never join this cleanup. Missing collector or storage failure yields unavailable, never permission.
