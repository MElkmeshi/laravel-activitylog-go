---
title: Causer resolver
weight: 11
---

The causer resolver handles resolving who caused an activity. Configure `Config.CauserResolver` with a context-aware function:

```go
cfg.CauserResolver = func(ctx context.Context) (*activitylog.Reference, error) {
    return &activitylog.Reference{Type: "system", ID: "importer"}, nil
}
```

For native authentication, use `AuthCauser[User]("user", attributes)`. It reads the authenticated ID at log time. The optional attributes function supplies safe user values for placeholders. It must match the application's native auth user type. Pass nil when only ID and type are needed.

Precedence is explicit builder causer, scoped `WithCauser`, then the configured resolver. A nil resolver result means anonymous. Resolver errors prevent persistence. Resolve a supplied ID in your application before constructing a reference if you need existence checks or authorization. The package does not assume a user model class or dynamically choose an auth guard.
