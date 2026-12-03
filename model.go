package activitylog

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/model"
)

// ModelReference identifies a saved model using its native primary key and morph
// name, never its route key. Attributes supply optional description placeholders.
func ModelReference[M any](m *M, attributes Attributes) (Reference, error) {
	if m == nil {
		return Reference{}, fmt.Errorf("activitylog: a saved model is required")
	}
	key := model.Keys([]M{*m})[0]
	if key == nil || reflect.ValueOf(key).IsZero() {
		return Reference{}, fmt.Errorf("activitylog: model must have a saved primary key")
	}
	return Reference{Type: model.MorphName[M](), ID: fmt.Sprint(key), Attributes: attributes}, nil
}

// For starts an activity performed on a saved application model. Use
// ModelReference when a snapshot needs description attributes or an explicit causer.
func For[M any](ctx context.Context, m *M) (*Pending, error) {
	ref, err := ModelReference(m, nil)
	if err != nil {
		return nil, err
	}
	return From(ctx).Activity().PerformedOn(ref), nil
}

// Log records an activity on a saved model using the context's logger.
// Configure callbacks edit the pending activity in order before it is logged.
// Use For when configuration needs to return an error, such as Tap.
func Log[M any](ctx context.Context, m *M, description string, configure ...func(*Pending)) (Record, error) {
	pending, err := For(ctx, m)
	if err != nil {
		return nil, err
	}
	for _, apply := range configure {
		apply(pending)
	}
	return pending.Log(ctx, description)
}

// Snapshot supplies formatted and raw attributes explicitly, including related values.
// Laravel Go has no PHP fillable, guarded or lazy-loading metadata to infer them from.
type Snapshot struct {
	Reference  Reference
	Attributes Attributes
	Raw        Attributes
	Fillable   []string
	Guarded    []string
}

// LogOptions selects safe attributes and controls event logging. Use DefaultOptions to start.
type LogOptions struct {
	LogName     *string
	Attributes  []string
	Except      []string
	RawValues   []string
	Fillable    bool
	Unguarded   bool
	OnlyDirty   bool
	LogEmpty    bool
	IgnoreOnly  []string
	Events      []string
	Disabled    bool
	Description func(string) string
}

func DefaultOptions() LogOptions {
	return LogOptions{LogEmpty: true, Events: []string{Created, Updated, Deleted, Restored}}
}

// Observer adapts an application's native model to activity snapshots and options.
// Snapshot also receives the original changes so accessors can reconstruct old formatted values.
type Observer[T any] struct {
	Snapshot      func(context.Context, T, []model.Change) (Snapshot, *Snapshot, error)
	Options       func(T) LogOptions
	BeforeLogging func(context.Context, T, *Activity) error
}

// Observe registers native synchronous listeners. Model writes and logs share transactions.
func Observe[T any](observer Observer[T]) []laravel.Listener {
	return []laravel.Listener{
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Created[T]) error {
			return observer.record(ctx, e.Model, Created, nil)
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Updated[T]) error {
			event := Updated
			for _, change := range e.Changes {
				if change.Column == "deleted_at" && !isNil(change.Old) && isNil(change.New) {
					event = Restored
				}
			}
			return observer.record(ctx, e.Model, event, e.Changes)
		}),
		laravel.ListenAtDispatch(func(ctx context.Context, e model.Deleted[T]) error {
			return observer.record(ctx, e.Model, Deleted, nil)
		}),
	}
}

func isNil(v any) bool {
	if v == nil {
		return true
	}
	r := reflect.ValueOf(v)
	return r.Kind() == reflect.Pointer && r.IsNil()
}

func (o Observer[T]) record(ctx context.Context, m T, event string, changes []model.Change) error {
	options := DefaultOptions()
	if o.Options != nil {
		options = o.Options(m)
	}
	if options.Disabled || !slices.Contains(options.Events, event) || ctx.Value(disabledKey) == true {
		return nil
	}
	logger := From(ctx)
	if !logger.cfg.Enabled {
		return nil
	}
	if event == Updated && len(options.IgnoreOnly) > 0 {
		meaningful := false
		for _, change := range changes {
			if !slices.Contains(options.IgnoreOnly, change.Column) {
				meaningful = true
				break
			}
		}
		if !meaningful {
			return nil
		}
	}
	now, old, err := o.Snapshot(ctx, m, changes)
	if err != nil {
		return err
	}
	selected := options.changes(event, now, old, logger.cfg.DefaultExceptAttributes)
	if !options.LogEmpty {
		empty := true
		for _, v := range selected {
			if len(v.(Attributes)) > 0 {
				empty = false
			}
		}
		if empty {
			return nil
		}
	}
	description := event
	if options.Description != nil {
		description = options.Description(event)
	}
	if description == "" {
		return nil
	}
	now.Reference.Attributes = now.Attributes
	pending := logger.Activity().PerformedOn(now.Reference).Event(event).WithChanges(selected)
	if options.LogName != nil {
		pending.InLog(*options.LogName)
	}
	if o.BeforeLogging != nil {
		pending.hooks = append(pending.hooks, func(ctx context.Context, a *Activity) error { return o.BeforeLogging(ctx, m, a) })
	}
	_, err = pending.Log(ctx, description)
	return err
}

// RecordEvent supports application-defined events in addition to the native lifecycle listeners.
func RecordEvent[T any](ctx context.Context, observer Observer[T], m T, event string) error {
	return observer.record(ctx, m, event, nil)
}

func (o LogOptions) changes(event string, now Snapshot, old *Snapshot, except []string) Attributes {
	names := map[string]bool{}
	for _, name := range o.Attributes {
		if name == "*" {
			for key := range now.Attributes {
				names[key] = true
			}
		} else {
			names[name] = true
		}
	}
	if o.Fillable {
		for _, name := range now.Fillable {
			names[name] = true
		}
	}
	if o.Unguarded && !slices.Contains(now.Guarded, "*") {
		for name := range now.Attributes {
			if !slices.Contains(now.Guarded, name) {
				names[name] = true
			}
		}
	}
	for _, name := range append(append([]string(nil), except...), o.Except...) {
		delete(names, name)
	}
	if len(names) == 0 {
		return Attributes{}
	}
	extract := func(snapshot *Snapshot) Attributes {
		result := Attributes{}
		for name := range names {
			var value any
			if snapshot != nil {
				values := snapshot.Attributes
				if slices.Contains(o.RawValues, name) {
					values = snapshot.Raw
				}
				value, _ = getPath(values, strings.ReplaceAll(name, "->", "."))
			}
			if strings.Contains(name, "->") {
				setPath(result, strings.ReplaceAll(name, "->", "."), value)
			} else {
				result[name] = value
			}
		}
		return result
	}
	current := extract(&now)
	if event == Deleted {
		return Attributes{"old": current}
	}
	result := Attributes{"attributes": current}
	if event == Updated {
		previous := extract(old)
		if o.OnlyDirty {
			for key, value := range current {
				if reflect.DeepEqual(value, previous[key]) {
					delete(current, key)
					delete(previous, key)
				}
			}
		}
		result["old"] = previous
	}
	return result
}

func setPath(values Attributes, path string, value any) {
	key, rest, ok := strings.Cut(path, ".")
	if !ok {
		values[key] = value
		return
	}
	nested, ok := values[key].(Attributes)
	if !ok {
		nested = Attributes{}
		values[key] = nested
	}
	setPath(nested, rest, value)
}
