---
title: Installation and setup
weight: 4
---

The package can be installed with Go modules:

```sh
go get github.com/spatie/laravel-activitylog-go@v0.1.2
```

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`. Register the package explicitly in `bootstrap/app.go`:

```go
import (
    activitylog "github.com/spatie/laravel-activitylog-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{activitylog.New()},
    }
}
```

The package registers its migration with the normal framework migrator. Run your application's migration command:

```sh
go run . migrate
```

The default table uses text polymorphic IDs, so integer IDs, UUIDs, ULIDs and leading-zero string IDs all work. Use the exact stored polymorphic type name when constructing a `Reference`. References do not automatically load models. Query the application's model explicitly when you need it, including its own soft-delete policy.

## Configuration

`ACTIVITYLOG_ENABLED` defaults to true. `ACTIVITYLOG_BUFFER_ENABLED` defaults to false. Invalid typed environment settings stop application startup. Configuration callbacks run after environment defaults:

```go
activitylog.New(func(cfg *activitylog.Config) {
    cfg.DefaultLogName = "application"
    cfg.CleanAfterDays = 365
    cfg.DefaultExceptAttributes = []string{"password", "remember_token"}
    cfg.CauserResolver = activitylog.AuthCauser[User]("user", func(user *User) activitylog.Attributes {
        return activitylog.Attributes{"name": user.Name}
    })
})
```

`User` is your application's native model. Without a resolver, activities are anonymous unless the builder or context supplies a causer. There is no runtime class registry from which to infer your user type or guard. A resolver error prevents logging.

`Store` replaces the activity model across saving, retrieval, buffering and cleanup. `SQLStore{Table: "audit_entries"}` selects a different table. Set `Connection` for a configured audit connection. Your application owns migrations for custom destinations. Set `SkipMigrations` to omit the default table. Do not register `Migrations()` twice.

## Database transactions

Pass the context from `db.Transaction` to model operations and logging. Immediate logs use that transaction and roll back with it. Model observers run synchronously through `ListenAtDispatch`.

Buffered and named-connection activity waits for the source transaction's outer commit. Rolling back a savepoint discards only its activity. An outer rollback discards its committed descendants too. Hooks and timestamps are captured when logging, not at commit time.

Named audit destinations are not atomically committed with the source database. If a write fails after commit, the source stays committed and Laravel reports `db.AfterCommitError`. Use an application outbox if you need crash-safe cross-database delivery. `db.Transaction` itself may return nil after a callback error, as documented by the framework.

For a job with buffering, retain one logger, pass `WithLogger` to model writes and call `Flush` before returning. See [buffering](advanced-usage/buffering.md).
