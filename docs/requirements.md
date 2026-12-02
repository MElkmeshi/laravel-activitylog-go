---
title: Requirements
weight: 3
---

This version requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

Configure a Laravel database driver and database URL. The package uses the native query and schema builders. Its integration tests run on real SQLite. MySQL and PostgreSQL use the framework's corresponding drivers, but are not covered by this package's database test matrix.

There is no PHP runtime, Composer, Rust toolchain or external executable requirement.
