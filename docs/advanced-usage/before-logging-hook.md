---
title: Before logging hook
weight: 8
---

You can register callbacks that run on every activity right before it is saved. This is useful for enriching activities with extra data without creating a custom activity model.

## Registering a callback

```go
func activityPackage() *activitylog.Package {
	return activitylog.New(func(cfg *activitylog.Config) {
		cfg.BeforeLogging = []activitylog.Hook{
			func(ctx context.Context, a *activitylog.Activity) error {
				a.Properties["application"] = "shop"
				return nil
			},
		}
	})
}
```

Both manual and automatic model-event logs now include the application property.

## Multiple callbacks

Add multiple hooks to `BeforeLogging`. They run in the order they appear in the slice. Return an error to prevent the activity from being saved.

## Example: batch UUID

Add a nullable `batch_uuid` column with an application migration, then set `a.Extra["batch_uuid"]` in a hook. Read the request's batch ID from context so all activities in that request share it. SQLStore writes extra columns, but use a custom store to hydrate those columns into your own return model.
