---
title: Upgrading
weight: 7
---

This is the first Go release. PHP and Rust APIs are references, not binary-compatible dependencies. See [customizing actions](advanced-usage/customizing-actions.md) for the Go extension points.

Go-specific differences are documented with their features. There is no automatic PHP trait discovery or lazy-loading, and native authentication requires a typed resolver. Log names are non-null strings. HTTP buffers flush before sending the response and jobs flush explicitly. Polymorphic IDs are text. JSON numbers decode as `json.Number`.

Releases start at `v0.1.0` and advance by patches only, including deliberate breaking changes. Read the changelog before updating. The documentation alias `v1` is not a Go major version.
