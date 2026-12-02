---
title: Logging activity
weight: 1
---

This is the most basic way to log activity:

```go
record, err := activitylog.From(ctx).Activity().Log(ctx, "Look mum, I logged something")
```

Always handle the error. A disabled log returns a nil record and no error. Immediate logging returns the persisted `Record`. `record.ActivityData()` returns its standard fields. A custom store may return your application's own native model.

You can retrieve activities using `From(ctx).Query(ctx, Filter{})`. Results are ordered by ID. Set `Filter.Limit` or use a native query for pagination.

## Setting a subject

You can specify on which object the activity is performed by using `PerformedOn`:

```go
record, err := activitylog.From(ctx).Activity().
    PerformedOn(activitylog.Reference{Type: "article", ID: "007"}).
    Log(ctx, "edited")
```

Both the type and ID are stored. Models are not lazy-loaded. Use `model.Find[Article](ctx, *record.ActivityData().SubjectID)` when needed.

## Setting a causer

Set who or what caused the activity with `CausedBy(Reference{Type: "user", ID: "42"})`. Without it, the package resolves the causer when `Log` is called, not when the builder is created. `Tap` resolves it before the callback and freezes that choice. `Anonymous()` explicitly suppresses default resolution.

## Setting custom properties

```go
record, err := activitylog.From(ctx).Activity().
    WithProperties(activitylog.Attributes{"request": activitylog.Attributes{"ip": "127.0.0.1"}}).
    WithProperty("source", "import").
    Log(ctx, "edited")
```

`record.ActivityData().Property("request.ip", "unknown")` reads a dot-separated property. A missing key returns the supplied fallback. Explicit JSON null stays nil. Properties are separate from `AttributeChanges`.

Decoded JSON numbers use `json.Number`, preserving integers larger than JavaScript's safe range. Related values in snapshots should be JSON-compatible maps. Functions, cycles and non-finite numbers fail before persistence.

## Setting custom created date

Use `CreatedAt(date.Now(ctx).AddDate(0, 0, -10))` for historical records. Otherwise the package uses the framework's testable clock.

## Setting custom event

Use `Event("verified")`. The built-in constants are `Created`, `Updated`, `Deleted` and `Restored`. Custom event names work too.

## Tap Activity before logged

```go
pending := activitylog.From(ctx).Activity()
err := pending.Tap(ctx, func(ctx context.Context, a *activitylog.Activity) error {
    a.Properties["source"] = "import"
    return nil
})
if err != nil {
    return err
}
record, err := pending.Log(ctx, "edited")
```

`Tap` runs before description replacement. Put custom database columns in `Extra` after adding them with an application migration. Built-in column names cannot be replaced through `Extra`. Use a custom `Store` to hydrate custom columns into your own model. Call `Log` once per builder, then start another activity.
