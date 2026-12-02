---
title: Introduction
weight: 1
---

The `spatie/laravel-activitylog-go` package provides functions to log the activities of the users of your app. It can also automatically log model events. All activity will be stored in the `activity_log` table.

Here's a little demo of how you can use it:

```go
record, err := activitylog.From(ctx).Activity().Log(ctx, "Look mum, I logged something")
```

You can retrieve all activity using the configured store:

```go
activities, err := activitylog.From(ctx).Query(ctx, activitylog.Filter{})
```

Here's a more advanced example:

```go
record, err := activitylog.From(ctx).Activity().
    PerformedOn(activitylog.Reference{Type: "article", ID: "007"}).
    CausedBy(activitylog.Reference{Type: "user", ID: "42"}).
    WithProperty("customProperty", "customValue").
    Log(ctx, "Look mum, I logged something")
if err != nil {
    return err
}
if record != nil {
    value := record.ActivityData().Property("customProperty", nil)
    _ = value
}
```

See [logging model events](advanced-usage/logging-model-events.md) to track `created`, `updated`, `deleted` and restored events. An update records selected new values in `AttributeChanges["attributes"]` and previous values in `AttributeChanges["old"]`. Custom properties are separate from attribute changes.

Start with [installation and setup](installation-and-setup.md). This is a native Laravel Go package, not a wrapper around PHP.
