---
title: Before logging hook
weight: 8
---

You can register callbacks that run on every activity right before it is saved. This is useful for enriching activities with extra data without creating a custom activity model.

## Registering a callback

```go
activitylog.New(func(cfg *activitylog.Config) {
    cfg.BeforeLogging = []activitylog.Hook{
        func(ctx context.Context, a *activitylog.Activity) error {
            a.Properties["application"] = "shop"
            return nil
        },
    }
})
```

Both manual and automatic model-event logs run these hooks. Multiple hooks run in slice order. The settings belong to one application, not a global registry. Hooks must be safe for concurrent requests. Read request-specific values from their context instead of capturing mutable request state in configuration.

## Hook order

The package resolves the causer, fills timestamps, replaces description placeholders, runs `TransformChanges`, runs the observer's `BeforeLogging`, then runs package hooks. `LogAction` receives that completed draft and the selected save function. Return an error from a hook to prevent persistence.

`Tap` runs earlier, before description replacement. Hook edits and timestamps are snapshotted before deferred writes.

## Example: batch UUID

Add a nullable `batch_uuid` column with an application migration, then set `a.Extra["batch_uuid"]` in a hook. Read the request's batch ID from context so all activities in that request share it. SQLStore writes extra columns, but use a custom store to hydrate those columns into your own return model.
