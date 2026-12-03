# Changelog

All notable changes will be documented here.

## v0.1.2

- Add `Log(ctx, model, description, configure...)` for one-call model activity logging.
- Keep pending-activity configuration and all scoped logger customization available.

## v0.1.1

- Add `For` and `ModelReference` helpers for saved application models.
- Use native primary keys and morph aliases rather than custom route keys.
- Document model-based subjects and causers while keeping explicit references and custom stores.

## v0.1.0

- Initial Go port of Laravel Activitylog, based on the PHP v5 source and the Rust port.
- Native Laravel registration, migrations, model-event observers and cleanup command.
- Fluent manual logging, properties, placeholders, multiple logs and change detection.
- Replaceable activity storage and models, causer resolution, hooks and actions.
- Transaction-aware buffering with ordered bulk inserts, rollback and retry support.
- Documentation follows the PHP page hierarchy and describes Go-specific differences.
