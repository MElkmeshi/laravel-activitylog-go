---
title: Introduction
weight: 1
---

The `spatie/laravel-activitylog-go` package provides functions to log the activities of the users of your app. It can also automatically log model events. All activity will be stored in the `activity_log` table.

Here's a little demo of how you can use it:

```go
func logEdit(ctx context.Context, article *Article) (activitylog.Record, error) {
    return activitylog.Log(ctx, article, "Look mum, I logged something")
}
```

Import `context` and `github.com/spatie/laravel-activitylog-go`. `Article` is your saved application model. `Log` also accepts callbacks that configure its `*activitylog.Pending` before logging. Use `For` when you need to retain the builder or handle errors from `Tap`. Both use your configured logger and customization points. You can retrieve all activity using the configured store:

```go
func allActivity(ctx context.Context) ([]activitylog.Record, error) {
    return activitylog.From(ctx).Query(ctx, activitylog.Filter{})
}
```

To add properties and a saved user as the causer:

```go
func logUserEdit(ctx context.Context, article *Article, user *User) (activitylog.Record, error) {
    pending, err := activitylog.For(ctx, article)
    if err != nil {
        return nil, err
    }
    causer, err := activitylog.ModelReference(user, nil)
    if err != nil {
        return nil, err
    }
    return pending.CausedBy(causer).
        WithProperty("customProperty", "customValue").
        Log(ctx, "Look mum, I logged something")
}
```

`User` is your application's user model. Check the returned error before using the record. A disabled log returns a nil record without an error. For a non-nil record, `record.ActivityData().Property("customProperty", nil)` reads the custom value.

See [logging model events](advanced-usage/logging-model-events.md) to track `created`, `updated`, `deleted` and restored events. An update records selected new values in `AttributeChanges["attributes"]` and previous values in `AttributeChanges["old"]`. Custom properties are separate from attribute changes.

Start with [installation and setup](installation-and-setup.md). This is a native Laravel Go package, not a wrapper around PHP.
