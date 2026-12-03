---
title: Buffering activities
weight: 8
---

By default, each activity is saved to the database immediately with its own insert query. If your application logs many activities during a single request, this can result in a significant number of queries.

When buffering is enabled, activities are collected in memory and inserted in bulk within one transaction.

## When to use buffering

Only enable buffering if your application logs a high volume of activities per request. For most applications that log a handful of activities per request, the default behavior is fine.

## Enabling the buffer

```text
ACTIVITYLOG_BUFFER_ENABLED=true
```

Or set `Config.Buffer = true`. The package installs middleware that gives each HTTP request its own logger. Existing manual logging and model observers share that request's buffer.

## How it works

Unlike PHP's terminating callback, Go HTTP buffers flush after the handler returns but before its response is sent. A flush failure becomes a failed response rather than being hidden after success. Failed handler responses still flush activity that was not rolled back.

Activities with matching columns are inserted together in logging order. Records join the buffer only after their source transaction commits. A rollback discards them.

## Things to be aware of

### No ID until flush

Buffered activities do not have a database ID until the buffer is flushed. If you need the activity ID immediately, do not enable buffering.

### Works with queues

Jobs and commands explicitly retain their logger and flush it before returning. There is no shutdown hook and no process-wide shared buffer:

```go
func updateArticle(ctx context.Context, article *Article) error {
	logger := activitylog.From(ctx).Buffered()
	scoped := activitylog.WithLogger(ctx, logger)
	if err := model.Update(scoped, article, db.Values{"name": "New name"}); err != nil {
		return err
	}
	return logger.Flush(scoped)
}
```

`WithLogger` makes automatic model-event logging use the same buffer.
