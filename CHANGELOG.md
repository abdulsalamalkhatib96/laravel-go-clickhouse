# Changelog

## v1.0.0

- Stabilize the analytics core. Keep the Laravel Go integration experimental.
- Count scan errors as failed operations for telemetry and cover per-query ceilings on the server.
- Verify one million synthetic events and per-currency rankings across a process restart.

- Added named native and HTTP pools, typed query limits, diagnostics, explicit scans and single-owner batches.
- Added experimental Laravel Go services and commands, forward migration journal, bounded worker, analytics and outbox examples.
- Added real-server tests, TLS proxy fixture, parser fuzzing and a 5,000-row benchmark.
- Raised the minimum Go toolchain to 1.27.5 and updated x/net to v0.64.0 following vulnerability scanning.
