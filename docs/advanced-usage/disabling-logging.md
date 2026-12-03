---
title: Disabling logging
weight: 6
---

Set `ACTIVITYLOG_ENABLED=false` to disable the package application-wide. For a specific model instance, return `LogOptions.Disabled = true` from its observer's options callback.

## Without logging

You can disable logging for a scope with `WithoutLogging`:

```go
func withoutActivity(ctx context.Context) (activitylog.Record, error) {
	quiet := activitylog.WithoutLogging(ctx)
	return activitylog.From(quiet).Activity().Log(quiet, "not saved")
}
```

Manual logs and observed model writes that receive `quiet` do not save activity. The example returns a nil record without an error. Use the original `ctx` to enable logging again.
