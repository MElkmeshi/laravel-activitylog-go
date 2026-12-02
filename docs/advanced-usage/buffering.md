---
title: Buffering activities
weight: 8
---

By default, each activity is saved to the database immediately with its own insert query. If your application logs many activities during a single request, this can result in a significant number of queries.

When buffering is enabled, activities are collected in memory and inserted in bulk within one transaction. Only enable buffering for high-volume logging.

## Enabling the buffer

```text
ACTIVITYLOG_BUFFER_ENABLED=true
```

Or set `Config.Buffer = true`. The package installs middleware that gives each HTTP request its own logger. Existing manual logging and model observers share that request's buffer.

## How it works

Unlike PHP's terminating callback, Go HTTP buffers flush after the handler returns but before its response is sent. A flush failure becomes a failed response rather than being hidden after success. Failed handler responses still flush activity that was not rolled back.

SQLStore groups consecutive records with matching columns, preserving log order. Large groups are split into bounded queries. Custom stores use `Save` per record unless they also implement `BatchStore`. Both paths run inside one transaction.

Records join the buffer only after their source transaction commits. A rollback discards them. Call `Flush` inside a transaction to schedule its flush after commit. Failed inserts roll back the whole flush and retain pending activity for retry. If a connection or cancellation error leaves commit outcome uncertain, inspect persisted data before retrying.

## No ID until flush

Buffered `Log` returns a detached standard draft with ID zero. Later mutations of the input maps or returned draft do not change the pending insert. Query the selected store after a successful flush to retrieve persisted records. Custom models are constructed by their store at flush time.

## Jobs and commands

Jobs and commands explicitly retain their logger and flush it before returning. There is no shutdown hook and no process-wide shared buffer:

```go
logger := activitylog.From(ctx).Buffered()
scoped := activitylog.WithLogger(ctx, logger)
if err := model.Update(scoped, &article, db.Values{"name": "New name"}); err != nil {
    return err
}
return logger.Flush(scoped)
```

`WithLogger` makes automatic observers use the same buffer. Do not create a new logger for every operation in a buffered job. Keep it until flush succeeds or you deliberately abandon that job's pending audit data.
