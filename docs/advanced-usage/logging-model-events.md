---
title: Logging model events
weight: 1
---

The package can automatically log events such as when a model is created, updated and deleted. Register `Observe` listeners for each model in the application's `Listeners` option. A typed `Observer` supplies the model's identity, snapshots and optional logging policy.

```go
func activityOptions() laravel.Options {
	observer := activitylog.Observer[Article]{
		Snapshot: func(ctx context.Context, article Article, changes []model.Change) (activitylog.Snapshot, *activitylog.Snapshot, error) {
			current := activitylog.Snapshot{
				Reference:  activitylog.Reference{Type: "article", ID: strconv.FormatInt(article.ID, 10)},
				Attributes: activitylog.Attributes{"name": article.Name, "text": article.Text},
			}
			previous := current
			previous.Attributes = activitylog.Attributes{"name": article.Name, "text": article.Text}
			for _, change := range changes {
				previous.Attributes[change.Column] = change.Old
			}
			return current, &previous, nil
		},
		Options: func(article Article) activitylog.LogOptions {
			options := activitylog.DefaultOptions()
			options.Attributes = []string{"name", "text"}
			return options
		},
	}
	return laravel.Options{
		Packages:  []laravel.Package{activitylog.New()},
		Listeners: activitylog.Observe(observer),
	}
}
```

`Article` is your native model. Import `context`, `strconv`, `go.laravel.com/model`, this package and alias `go.laravel.com` as `laravel`. Omitting `Options` records events without tracking attributes.

## Basics of Logging Configuration

Set `Fillable` to log all names supplied in `Snapshot.Fillable`. Set `Unguarded` to log attributes not listed in `Snapshot.Guarded`. These can be combined with `Attributes`, including `[]string{"*"}` to log every attribute.

## Basic example of what is logged

Creating an article records `Event` and `Description` as `created`, with selected values under `AttributeChanges["attributes"]`. Updating it records both `attributes` and `old`. Deleting it records only `old`.

The snapshot function receives native `model.Change` values on update. Reconstruct old formatted or related values there when those differ from stored values.

## Customizing the events being logged

Set `LogOptions.Events` to a list such as `[]string{activitylog.Deleted}`. Use `RecordEvent(ctx, observer, article, "published")` for an application-defined event and include that name in `Events`.

## Customizing the description

Set `LogOptions.Description = func(event string) string { return "This model has been " + event }`. An empty description suppresses that event.

## Customizing the log name

Set `LogOptions.LogName` to a string pointer. Nil uses the configured default.

## Skipping logging when only certain attributes change

Set `IgnoreOnly = []string{"text", "updated_at"}`. Updates are skipped when no changed native column remains after removing those names. This does not remove attributes from output when another change triggers the log.

## Logging only the changed attributes

Set `OnlyDirty = true`. Equal selected values disappear from both the new and old maps. JSON selections are compared at their top-level output key, matching the PHP implementation.

## Logging directly related model attributes

Include related values in `Snapshot.Attributes`, such as `{"author": {"name": "Freek"}}`, and select `author.name`. The result uses the literal key `author.name`. Load relationships explicitly. Use nil for missing relationships.

## Logging only a specific JSON attribute sub-key

Select `preferences->notifications->status`. Only that path is written, nested under `preferences`. Other subkeys are omitted unless selected separately. Snapshots must expose JSON objects as `Attributes` or `map[string]any`.

## Prevent saving logs that have no changed attribute

Set `OnlyDirty = true` and `LogEmpty = false`. This prevents empty logs when selected attributes did not change.

## Excluding attributes from the log output

Set `Except = []string{"password"}`. Package-wide `DefaultExceptAttributes` is merged with this list. Exclusions match selected attribute names exactly, as in PHP. To exclude a selected JSON path, use its full arrow name. Do not select the whole parent object if it contains secrets you want to omit.

## Using the CausesActivity relationship

To retrieve activities caused by a model, use `Filter{Causer: &reference}`. Go does not need a trait for this.

## Using the HasActivity relationship

To retrieve activities performed on a model, use `Filter{Subject: &reference}`. Both filters include the model type as well as its ID.

## Using the ActivityEvent enum

Use the string constants `Created`, `Updated`, `Deleted` and `Restored`. All event APIs also accept custom strings.

## Logging restored events

The observer recognizes an update that changes `deleted_at` from a non-nil value to nil and records `restored`, not a duplicate `updated`. Laravel Go v0.1.0 has no PHP SoftDeletes trait. Your application owns the soft-delete behavior and filtering. For a custom deleted column or restoration mechanism, dispatch an application event with `RecordEvent`.

## Querying activity

Use the logger's `Query` method to retrieve activity. Combine subject, causer, log and event filters with `activitylog.Filter`. See [logging activity](../basic-usage/logging-activity.md).

## Disabling logging on demand

Return `LogOptions.Disabled = true` for a specific model instance, or pass a `WithoutLogging` context to suppress all package activity in that scope. Other model listeners continue running.

### Enable logging again

Use the original context to log again after a `WithoutLogging` scope.

## Tap Activity before logged from event

Set `Observer.BeforeLogging` to `func(context.Context, Article, *Activity) error`. It runs after description resolution and change transformation, before package-wide hooks and saving. Return an error to fail logging.

## Logging on pivot models

A pivot model needs a stable identity to be an activity subject. Supply that identity in its snapshot and register its own typed observer. There is no automatic pivot-model discovery.

Native bulk updates and deletes do not dispatch per-model events. Use individual model operations when activity logs are required.
