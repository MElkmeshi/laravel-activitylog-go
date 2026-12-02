---
title: Disabling logging
weight: 6
---

You can disable all package logging for a scope with `WithoutLogging`:

```go
quiet := activitylog.WithoutLogging(ctx)
record, err := activitylog.From(quiet).Activity().Log(quiet, "not saved")
```

Manual logs and observed model writes that receive `quiet` do not save activity. `record` is nil and `err` is nil. Other event listeners still run. Use the original `ctx` to enable logging again. Derived contexts do not change their parents or concurrent requests.

Set `ACTIVITYLOG_ENABLED=false` to disable the package application-wide. Explicit configuration callbacks may override that default. For a specific model instance, return `LogOptions.Disabled = true` from its observer's options callback.
