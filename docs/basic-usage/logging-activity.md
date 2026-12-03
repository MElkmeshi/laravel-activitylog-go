---
title: Logging activity
weight: 1
---

This is the most basic way to log activity:

```go
func logActivity(ctx context.Context) (activitylog.Record, error) {
    return activitylog.From(ctx).Activity().Log(ctx, "Look mum, I logged something")
}
```

Always handle the error. A disabled log returns a nil record and no error. Immediate logging returns the persisted `Record`. `record.ActivityData()` returns its standard fields. A custom store may return your application's own native model.

You can retrieve activities using `From(ctx).Query(ctx, Filter{})`. Results are ordered by ID. Set `Filter.Limit` or use a native query for pagination.

## Setting a subject

Start an activity for a saved application model:

```go
func logEdit(ctx context.Context, article *Article) (activitylog.Record, error) {
    return activitylog.Log(ctx, article, "edited")
}
```

`Log` and `For` use Laravel's primary key and morph name, never a custom route key. Nil and zero-key models return an error. Persist the model first. Native morph names default to the singular snake-case type name. Implement `MorphName() string` when existing records use a different alias.

Pass callbacks to configure the pending activity in order:

```go
func logPublished(ctx context.Context, article *Article) (activitylog.Record, error) {
    return activitylog.Log(ctx, article, "published", func(pending *activitylog.Pending) {
        pending.InLog("news").Event("published").WithProperty("source", "editor")
    })
}
```

The shortcut uses the context's logger, including `WithLogger` overrides, custom stores and models, actions, hooks, buffering and causer resolution. For fallible setup such as `Tap`, use `pending, err := activitylog.For(ctx, article)`, check the error, configure it, then call `pending.Log`.

`ModelReference(&article, activitylog.Attributes{"title": article.Title})` returns a reference with explicit placeholder attributes. Pass it to `PerformedOn` when descriptions need a snapshot. `PerformedOn(activitylog.Reference{Type: "article", ID: "007"})` remains available for external identities or explicit mappings.

Both the type and ID are stored. Models are not lazy-loaded. Use `model.Find[Article](ctx, *record.ActivityData().SubjectID)` when needed.

## Setting a causer

Set who or what caused the activity with `CausedBy(Reference{Type: "user", ID: "42"})`. Without it, the package resolves the causer when `Log` is called, not when the builder is created. `Tap` resolves it before the callback and freezes that choice. `Anonymous()` explicitly suppresses default resolution.

For a saved model, use `causer, err := activitylog.ModelReference(&user, nil)`, handle the error, then call `pending.CausedBy(causer)`. The model helper does not change causer resolution or your configured store and logging actions.

## Setting custom properties

```go
func logImport(ctx context.Context) (activitylog.Record, error) {
    return activitylog.From(ctx).Activity().
        WithProperties(activitylog.Attributes{"request": activitylog.Attributes{"ip": "127.0.0.1"}}).
        WithProperty("source", "import").
        Log(ctx, "edited")
}
```

`record.ActivityData().Property("request.ip", "unknown")` reads a dot-separated property. A missing key returns the supplied fallback. Explicit JSON null stays nil. Properties are separate from `AttributeChanges`.

Decoded JSON numbers use `json.Number`, preserving integers larger than JavaScript's safe range. Related values in snapshots should be JSON-compatible maps. Functions, cycles and non-finite numbers fail before persistence.

## Setting custom created date

Use `CreatedAt(date.Now(ctx).AddDate(0, 0, -10))` for historical records. Otherwise the package uses the framework's testable clock.

## Setting custom event

Use `Event("verified")`. The built-in constants are `Created`, `Updated`, `Deleted` and `Restored`. Custom event names work too.

## Tap Activity before logged

```go
func logTapped(ctx context.Context) (activitylog.Record, error) {
    pending := activitylog.From(ctx).Activity()
    if err := pending.Tap(ctx, func(ctx context.Context, a *activitylog.Activity) error {
        a.Properties["source"] = "import"
        return nil
    }); err != nil {
        return nil, err
    }
    return pending.Log(ctx, "edited")
}
```

`Tap` runs before description replacement. Put custom database columns in `Extra` after adding them with an application migration. Built-in column names cannot be replaced through `Extra`. Use a custom `Store` to hydrate custom columns into your own model. Call `Log` once per builder, then start another activity.
