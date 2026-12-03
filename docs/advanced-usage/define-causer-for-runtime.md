---
title: Define causer for runtime
weight: 4
---

In many cases you may want to set the causer for a block of code, for example inside jobs where there's no logged-in user.

## Scoped causer

```go
func updateProduct(ctx context.Context, product *Product) error {
	scoped := activitylog.WithCauser(ctx, &activitylog.Reference{Type: "user", ID: "42"})
	return model.Update(scoped, product, db.Values{"name": "New name"})
}
```

Manual logs and model observers that receive `scoped` use this causer. The original `ctx` remains unchanged, including after errors or panics. Use `WithCauser(ctx, nil)` to request anonymous logging explicitly.

## Request or job causer

Keep passing the derived context for the rest of the request or job. There is no mutable process-global causer, so concurrent requests do not overwrite one another. An explicit builder `CausedBy` or `Anonymous` takes precedence over the context.
