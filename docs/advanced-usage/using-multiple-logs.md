---
title: Using multiple logs
weight: 5
---

## The default log

Without specifying a log name, activities are logged on `default`. Change `Config.DefaultLogName` to use a different name.

## Specifying a log

```go
record, err := activitylog.From(ctx).Activity().InLog("other-log").Log(ctx, "hi")
```

## Specifying a log for each model

Set `LogOptions.LogName` to a string pointer. Nil uses the package default. Go uses strings rather than PHP backed enums. Convert a custom string type with `string(value)` when calling `InLog`.

## Retrieving activity

```go
activities, err := activitylog.From(ctx).Query(ctx, activitylog.Filter{
    Logs: []string{"default", "other-log"},
})
```

An empty log slice applies no log filter. Combine it with `Subject`, `Causer` and `Event`. `Activity` is also a native model over the default table, so advanced queries can use `model.Query[activitylog.Activity]()`. Use the logger's `Query` when you configured a custom store or connection.

Log names are non-null strings in this Go schema. Use an empty string if you do not want a named log. This differs from PHP's nullable log name.
