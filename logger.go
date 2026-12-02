package activitylog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type scopeKey uint8

const (
	causerKey scopeKey = iota
	disabledKey
	loggerKey
)

type causerScope struct{ ref *Reference }

// WithCauser overrides the default actor, including an explicitly anonymous nil.
func WithCauser(ctx context.Context, ref *Reference) context.Context {
	return context.WithValue(ctx, causerKey, causerScope{ref})
}

// WithoutLogging suppresses package logs without muting unrelated model listeners.
func WithoutLogging(ctx context.Context) context.Context {
	return context.WithValue(ctx, disabledKey, true)
}

// WithLogger shares a request or job's explicit logger with model observers.
func WithLogger(ctx context.Context, logger *Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// SaveFunc persists an activity using the selected model.
type SaveFunc func(context.Context, *Activity) (Record, error)

// Hook edits a draft or returns an error to prevent logging.
type Hook func(context.Context, *Activity) error

// LogAction wraps saving after descriptions and hooks have been applied.
type LogAction func(context.Context, *Activity, SaveFunc) (Record, error)

// CleanAction replaces the retention policy while retaining the selected store.
type CleanAction func(context.Context, Store, time.Time, *string) (int64, error)

// Logger owns an explicitly scoped buffer. Builders are not safe for concurrent use.
// Separate builders and Flush may run concurrently. Hooks and custom stores must be concurrency-safe.
type Logger struct {
	cfg     Config
	mu      sync.Mutex
	flush   sync.Mutex
	pending []*Activity
}

// NewLogger constructs an independent logger from Defaults or application settings.
func NewLogger(cfg Config) *Logger {
	if cfg.Store == nil {
		cfg.Store = SQLStore{}
	}
	return &Logger{cfg: cfg}
}

// Buffered creates an independent buffer with the same settings and extension points.
func (l *Logger) Buffered() *Logger { cfg := l.cfg; cfg.Buffer = true; return NewLogger(cfg) }
func (l *Logger) PendingCount() int { l.mu.Lock(); defer l.mu.Unlock(); return len(l.pending) }

// Activity begins an independent draft. The causer and time are resolved when Log runs.
func (l *Logger) Activity() *Pending {
	return &Pending{logger: l, draft: Activity{LogName: l.cfg.DefaultLogName, Properties: Attributes{}, AttributeChanges: Attributes{}, Extra: Attributes{}}}
}

// Pending builds one activity. Call Log once, then create another builder.
type Pending struct {
	logger          *Logger
	draft           Activity
	subject, causer *Reference
	explicit        bool
	hooks           []Hook
}

func (p *Pending) PerformedOn(ref Reference) *Pending {
	p.subject = &ref
	p.draft.SubjectType = &ref.Type
	p.draft.SubjectID = &ref.ID
	return p
}
func (p *Pending) CausedBy(ref Reference) *Pending {
	p.causer = &ref
	p.explicit = true
	p.draft.CauserType = &ref.Type
	p.draft.CauserID = &ref.ID
	return p
}
func (p *Pending) Anonymous() *Pending {
	p.causer = nil
	p.explicit = true
	p.draft.CauserType = nil
	p.draft.CauserID = nil
	return p
}
func (p *Pending) InLog(name string) *Pending                { p.draft.LogName = name; return p }
func (p *Pending) Event(event string) *Pending               { p.draft.Event = event; return p }
func (p *Pending) WithProperties(values Attributes) *Pending { p.draft.Properties = values; return p }
func (p *Pending) WithProperty(key string, value any) *Pending {
	if p.draft.Properties == nil {
		p.draft.Properties = Attributes{}
	}
	p.draft.Properties[key] = value
	return p
}
func (p *Pending) WithChanges(values Attributes) *Pending {
	p.draft.AttributeChanges = values
	return p
}
func (p *Pending) CreatedAt(t time.Time) *Pending { p.draft.CreatedAt = t; return p }

// Tap resolves the default causer now, then edits the draft before description replacement.
func (p *Pending) Tap(ctx context.Context, hook Hook) error {
	if err := p.resolveCauser(ctx); err != nil {
		return err
	}
	p.explicit = true
	return hook(ctx, &p.draft)
}

func (p *Pending) resolveCauser(ctx context.Context) error {
	if p.explicit {
		return nil
	}
	var ref *Reference
	if scope, ok := ctx.Value(causerKey).(causerScope); ok {
		ref = scope.ref
	} else if p.logger.cfg.CauserResolver != nil {
		var err error
		ref, err = p.logger.cfg.CauserResolver(ctx)
		if err != nil {
			return err
		}
	}
	if ref != nil {
		p.CausedBy(*ref)
	} else {
		p.Anonymous()
	}
	return nil
}

// Log returns nil when disabled. Buffered or cross-connection deferred records have no ID yet.
func (p *Pending) Log(ctx context.Context, description string) (Record, error) {
	if !p.logger.cfg.Enabled || ctx.Value(disabledKey) == true {
		return nil, nil
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := p.resolveCauser(ctx); err != nil {
		return nil, err
	}
	if p.draft.CreatedAt.IsZero() {
		p.draft.CreatedAt = date.Now(ctx)
	}
	p.draft.UpdatedAt = date.Now(ctx)
	if p.draft.Description == "" {
		p.draft.Description = description
	}
	if f := p.logger.cfg.ResolveDescription; f != nil {
		p.draft.Description = f(&p.draft, p.subject, p.causer)
	} else {
		p.draft.Description = resolveDescription(&p.draft, p.subject, p.causer)
	}
	for _, hook := range append(append([]Hook{p.logger.cfg.TransformChanges}, p.hooks...), p.logger.cfg.BeforeLogging...) {
		if hook != nil {
			if err := hook(ctx, &p.draft); err != nil {
				return nil, err
			}
		}
	}
	a, err := p.draft.snapshot()
	if err != nil {
		return nil, err
	}
	save := p.logger.save
	if action := p.logger.cfg.LogAction; action != nil {
		return action(ctx, a, save)
	}
	return save(ctx, a)
}

func (a Activity) snapshot() (*Activity, error) {
	type stored struct {
		Activity
		Extra Attributes
	}
	data, err := json.Marshal(stored{Activity: a, Extra: a.Extra})
	if err != nil {
		return nil, err
	}
	var copy stored
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&copy); err != nil {
		return nil, err
	}
	copy.Activity.Extra = copy.Extra
	return &copy.Activity, nil
}

func (l *Logger) destination(ctx context.Context) context.Context {
	if l.cfg.Connection != "" {
		return db.Connection(ctx, l.cfg.Connection)
	}
	return ctx
}

func (l *Logger) save(ctx context.Context, a *Activity) (Record, error) {
	if l.cfg.Buffer || l.cfg.Connection != "" {
		frozen, err := a.snapshot()
		if err != nil {
			return nil, err
		}
		err = db.AfterCommit(ctx, func(committed context.Context) error {
			if l.cfg.Buffer {
				l.mu.Lock()
				l.pending = append(l.pending, frozen)
				l.mu.Unlock()
				return nil
			}
			_, err := l.cfg.Store.Save(l.destination(committed), frozen)
			return err
		})
		if !l.cfg.Buffer && err == nil {
			a.ID = frozen.ID
		}
		return a, err
	}
	return l.cfg.Store.Save(ctx, a)
}

// Flush saves the buffer in order in one transaction. Failed writes retain the buffer for retry.
// Inside a transaction it waits for commit. Rolled-back savepoints discard the flush request.
func (l *Logger) Flush(ctx context.Context) error {
	return db.AfterCommit(ctx, func(ctx context.Context) error {
		l.flush.Lock()
		defer l.flush.Unlock()
		l.mu.Lock()
		pending := append([]*Activity(nil), l.pending...)
		l.mu.Unlock()
		if len(pending) == 0 {
			return nil
		}
		err := db.Transaction(l.destination(ctx), func(tx context.Context) error {
			copies := make([]*Activity, len(pending))
			for i, a := range pending {
				var err error
				copies[i], err = a.snapshot()
				if err != nil {
					return err
				}
			}
			if store, ok := l.cfg.Store.(BatchStore); ok {
				return store.SaveBatch(tx, copies)
			}
			for _, a := range copies {
				if _, err := l.cfg.Store.Save(tx, a); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		l.mu.Lock()
		l.pending = l.pending[len(pending):]
		l.mu.Unlock()
		return nil
	})
}

func (l *Logger) Query(ctx context.Context, filter Filter) ([]Record, error) {
	return l.cfg.Store.Query(l.destination(ctx), filter)
}

// Clean deletes records strictly older than days calendar days. An exact cutoff survives.
func (l *Logger) Clean(ctx context.Context, days int, log *string) (int64, error) {
	if days <= 0 || days > 3650000 {
		return 0, fmt.Errorf("activitylog: retention must be between 1 and 3650000 days")
	}
	cutoff := date.Now(ctx).AddDate(0, 0, -days)
	if action := l.cfg.CleanAction; action != nil {
		return action(l.destination(ctx), l.cfg.Store, cutoff, log)
	}
	return l.cfg.Store.Clean(l.destination(ctx), cutoff, log)
}

var placeholder = regexp.MustCompile(`:[a-zA-Z0-9._-]+`)

func resolveDescription(a *Activity, subject, causer *Reference) string {
	return placeholder.ReplaceAllStringFunc(a.Description, func(token string) string {
		trimmed := strings.TrimRight(token, ".")
		root, path, ok := strings.Cut(trimmed[1:], ".")
		if !ok {
			return token
		}
		values := a.Properties
		if root != "properties" {
			var ref *Reference
			if root == "subject" {
				ref = subject
			} else if root == "causer" {
				ref = causer
			} else {
				return token
			}
			if ref == nil {
				return token
			}
			values = Attributes{"id": ref.ID, "type": ref.Type}
			for k, v := range ref.Attributes {
				values[k] = v
			}
		}
		value, found := getPath(values, path)
		if !found || value == nil {
			return token
		}
		switch reflect.TypeOf(value).Kind() {
		case reflect.String, reflect.Bool,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64:
			return fmt.Sprint(value) + token[len(trimmed):]
		default:
			return token
		}
	})
}
