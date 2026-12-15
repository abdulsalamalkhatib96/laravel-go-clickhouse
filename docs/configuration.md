# Configuration

FromEnv reads CLICKHOUSE_URL and optionally CLICKHOUSE_PROTOCOL. Supply a port and database. Use clickhouse:// or clickhouses:// for native, http:// or https:// for HTTP. A protocol override must match native or http. Query strings and fragments are rejected. Percent-encode user information. Prefer credentials injected at startup. Do not print configuration, driver errors, query text or arguments.

For multiple names build a Config mapping names to Pool values. Address is host:port. Database, application and pool names must be ASCII identifiers up to 63 characters. Username defaults to default. Plaintext connections are limited to loopback or localhost. Set TLS for remote endpoints and optionally supply Roots for a private CA. HTTPS requires a password for the driver's password authentication mode. Client certificate authentication is outside the wrapper.

| Pool setting | Default |
| --- | --- |
| DialTimeout / QueryTimeout / Lifetime | 5s / 30s / 1h |
| MaxOpen / MaxIdle | 10 / min(4, MaxOpen) |
| Compression | none, also accepts lz4 or zstd |
| Application | laravel_go_clickhouse |
| Limits.Memory / ReadBytes | 1 GiB / 4 GiB |
| Limits.ReadRows / ResultRows | 100 million / 100 thousand |
| Limits.ResultBytes / Seconds | 64 MiB / 30 |

Limits use zero for inheritance and clamp overrides to the parent ceiling. Enforce quotas on the server as well. QueryTimeout includes iteration or batch assembly. Use a fresh options context for each operation.

```go
ctx = ch.WithOptions(ctx, ch.Options{
    Limits: ch.Limits{ResultRows: 1000, Seconds: 3},
    Observe: func(e ch.Event) {
        // Export duration, failure and progress using low-cardinality labels.
    },
})
```

An omitted ID generates a UUID. Never reuse a caller ID across concurrent queries. Progress rows and bytes are driver-reported and may be unavailable. Observe runs synchronously on completion or Close. Keep it fast and concurrency-safe. Never use IDs as metric labels. Native borrows the underlying driver pool. Callers are responsible for settings and lifecycle on that path.
