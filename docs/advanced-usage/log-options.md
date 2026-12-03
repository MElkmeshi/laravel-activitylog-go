---
title: Log options
weight: 10
---

Customization of how your models will be logged is controlled by `Observer.Options`. This callback is optional. If omitted, the package logs events but no attribute changes.

Start with `DefaultOptions()` and change the fields you need:

```go
func articleOptions(article Article) activitylog.LogOptions {
	options := activitylog.DefaultOptions()
	options.Attributes = []string{"name", "text"}
	options.OnlyDirty = true
	options.LogEmpty = false
	return options
}
```

## Options

### DefaultOptions

Start with the default options. These log model events without attribute changes and keep events that have no changes.

### Logging all attributes

Set `Attributes = []string{"*"}` to log every attribute in the snapshot.

### Logging unguarded attributes

Set `Unguarded = true` to include attributes not listed in `Snapshot.Guarded`. A guarded list containing `*` excludes all attributes from this selection.

### Logging fillable attributes

Set `Fillable = true` to include names listed in `Snapshot.Fillable`. Set it to false to disable this selection. Go models have no mass-assignment metadata, so supply these names in your snapshot.

### Logging only dirty attributes

Set `OnlyDirty = true` to log only attributes that changed.

### Logging selected attributes

Set `Attributes` to the names you want to log. These are combined with fillable and unguarded selections.

### Excluding attributes

Set `Except` to the names you don't want logged. These are combined with package-wide exclusions.

### Ignoring changes to certain attributes

Set `IgnoreOnly` to column names that should not trigger an update log by themselves.

### Empty changes

Set `LogEmpty = false` to prevent saving activities without attribute changes. The default is true.

### Log name

Set `LogName` to a string pointer. Nil uses the package's default log.

### Raw attribute values

Set `RawValues` to the names that should be read from `Snapshot.Raw` instead of formatted attributes.

### Description for an event

Set `Description` to a `func(event string) string` that returns the description. Return an empty string to skip the event.

Set `Events` to choose which events to record. Set `Disabled = true` to skip logging for a model instance.
