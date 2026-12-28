# Internal maintenance contract

No public API/OpenAPI change.

`Store.PurgeExpiredSubmissions(context.Context,time.Duration,int) (int,error)`

Positive window and limit required. Deletes at most limit expired metadata rows, oldest candidates first, skips busy rows, returns count. Errors preserve a zero successful count for failed statements; callers must use the existing safe logger, never log keys. It is internal global maintenance and returns no collector data. Context cancellation propagates through pgx. Future service wiring uses the same window as Add.
