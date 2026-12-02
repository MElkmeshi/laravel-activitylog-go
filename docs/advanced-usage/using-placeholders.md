---
title: Using placeholders
weight: 4
---

When logging an activity you may use placeholders that start with `:subject`, `:causer`, or `:properties`. These placeholders will be replaced with values from the given subject, causer, or properties.

```go
record, err := activitylog.From(ctx).Activity().
    PerformedOn(activitylog.Reference{Type: "article", ID: "1", Attributes: activitylog.Attributes{"name": "article name"}}).
    CausedBy(activitylog.Reference{Type: "user", ID: "2", Attributes: activitylog.Attributes{"name": "user name"}}).
    WithProperty("laravel", "awesome").
    Log(ctx, "The subject name is :subject.name, the causer name is :causer.name and Laravel is :properties.laravel")
```

`id` and `type` are available on references without extra attributes. Dot-separated paths work for nested maps. Missing values, nulls, objects and arrays leave the token unchanged. Trailing periods are retained. Unknown placeholder roots are not replaced.

Go bools render as `true` or `false`, rather than PHP's `1` or empty string. Configure `ResolveDescription` if you need different formatting. A `Tap` description takes precedence over the description passed to `Log`.
