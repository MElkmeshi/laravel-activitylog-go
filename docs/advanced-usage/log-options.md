---
title: Log options
weight: 10
---

Customization of how your models will be logged is controlled by `Observer.Options`. This callback is optional. If omitted, the package logs events but no attribute changes.

Start with `DefaultOptions()` and change the fields you need:

```go
options := activitylog.DefaultOptions()
options.Attributes = []string{"name", "text"}
options.OnlyDirty = true
options.LogEmpty = false
```

## Options

| Go field | PHP option | Behavior |
| --- | --- | --- |
| `Attributes` | `logOnly`, `logAll` | Selected names or `[]string{"*"}` |
| `Fillable` | `logFillable`, `dontLogFillable` | Include the snapshot's `Fillable` names when true |
| `Unguarded` | `logUnguarded` | Include snapshot attributes except `Guarded`, unless guarded contains `*` |
| `OnlyDirty` | `logOnlyDirty` | Remove unchanged selected update values |
| `Except` | `logExcept` | Omit selected names, merged with package exclusions |
| `IgnoreOnly` | `dontLogIfAttributesChangedOnly` | Suppress updates when only these native columns change |
| `LogEmpty` | `logEmptyChanges`, `dontLogEmptyChanges` | Keep empty events when true, the default |
| `LogName` | `useLogName` | String pointer, nil uses the default log |
| `RawValues` | `useAttributeRawValues` | Read selected names from `Snapshot.Raw` |
| `Description` | `setDescriptionForEvent` | Callback, empty result suppresses an event |
| `Events` | `recordEvents`, `doNotRecordEvents` | Explicit event list |
| `Disabled` | per-model `disableLogging` | Suppress this model instance |

The final attribute set is the union of explicit, fillable and unguarded names, minus exclusions. Go models have no mass-assignment metadata, so your snapshot supplies `Fillable` and `Guarded` explicitly. Supply formatted values, raw values and old values at the snapshot boundary instead of relying on reflection or PHP-style magic.

Options are ordinary Go values. Functions are configured in code and are not serialized into queue payloads.
