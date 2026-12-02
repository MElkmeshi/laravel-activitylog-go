---
title: Customizing actions
weight: 7
---

The package exposes function hooks and a storage contract for its core operations. These replace PHP action inheritance and configured model class names.

## Available actions

`Config.LogAction` wraps persistence after description replacement and hooks. It receives the activity and a `SaveFunc` that uses the configured store and buffer policy. `Config.CleanAction` receives the selected store, cutoff and optional log name. Both apply to manual and framework entry points.

## Overriding an action

```go
cfg.LogAction = func(ctx context.Context, a *activitylog.Activity, save activitylog.SaveFunc) (activitylog.Record, error) {
    a.Description = "audit: " + a.Description
    return save(ctx, a)
}
```

Use `ResolveDescription` to replace placeholder formatting, `TransformChanges` to redact changes, and `BeforeLogging` to enrich records. To dispatch a custom queue job, implement the action in your application, register that job with `app.Jobs` and serialize only activity data. The package does not ship a job class or assume your queue policy.

## Manipulating changes

```go
cfg.TransformChanges = func(ctx context.Context, a *activitylog.Activity) error {
    for _, key := range []string{"attributes", "old"} {
        if values, ok := a.AttributeChanges[key].(activitylog.Attributes); ok {
            delete(values, "password")
        }
    }
    return nil
}
```

Observer-generated change maps are `Attributes` before saving. If you supplied decoded JSON manually, its nested maps are `map[string]any`, so handle that type too. Selecting safe attributes is preferable to redacting after capture.

## Custom activity models

Set `Config.Store` to a type implementing `Store`. Its `Save` can construct your native model and return it as a `Record`. Embed `Activity` in that model to inherit `ActivityData`. `Query` returns the same concrete record type. `Clean` implements retention for that model's destination.

```go
type Audit struct {
    activitylog.Activity
    Tenant string `json:"tenant"`
}

func (Audit) TableName() string { return "audits" }

func (AuditStore) Save(ctx context.Context, a *activitylog.Activity) (activitylog.Record, error) {
    record := &Audit{Activity: *a, Tenant: "shop"}
    return record, model.Create(ctx, record)
}
```

Implement `Query(context.Context, Filter) ([]Record, error)` and `Clean(context.Context, time.Time, *string) (int64, error)` on `AuditStore` too. `Filter.Apply(db.Table("audits"))` applies the standard filters to a native query. For example, call `.Get[Audit](ctx)` and convert the resulting slice to `[]Record` containing pointers to those models. Cleanup can delegate to `SQLStore{Table: "audits"}.Clean` if the standard retention columns apply.

Register your schema with application migrations. Set `SkipMigrations` if you do not want the default table. The selected store is used across immediate saves, queries, buffered flushes and the cleanup command. Writes must honor the supplied transaction context. Do not embed SQLStore in a custom store that overrides `Save` unless its inherited `SaveBatch` is also correct for your custom model. Prefer composition or implement `BatchStore` explicitly.

## Overridable behavior

| PHP extension point | Go replacement |
| --- | --- |
| activity model | `Store` and `Record` |
| `resolveDescription`, `replacePlaceholders` | `Config.ResolveDescription` |
| `transformChanges` | `Config.TransformChanges` |
| subject `beforeActivityLogged` | `Observer.BeforeLogging` |
| global `beforeLogging` | `Config.BeforeLogging` |
| `save` | `Config.LogAction`, `SaveFunc`, `Store.Save` |
| cleanup cutoff and deletion | `Config.CleanAction`, `Store.Clean` |
| causer resolver | `Config.CauserResolver`, `WithCauser` |
