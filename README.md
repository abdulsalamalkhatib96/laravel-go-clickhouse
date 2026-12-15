# Laravel Go ClickHouse

Named analytical connections over the official ClickHouse Go driver. The core can be imported without Laravel. The experimental Laravel Go package adds service lookup and opt-in CLI commands.

**v1.0.0 analytics core.** The Laravel Go adapter remains experimental. See [release notes](docs/release-v1.0.0.md). Go 1.27.5 is the minimum. See [compatibility](COMPATIBILITY.md) for tested versions and limitations.

## Try it

Start an isolated local test server with no production data. The following container allows passwordless access through loopback ports. Use a dedicated network and credentials outside local testing.

```sh
docker run --rm -d --name analytics-dev \
  -e CLICKHOUSE_SKIP_USER_SETUP=1 \
  -p 127.0.0.1:19000:9000 -p 127.0.0.1:18123:8123 \
  clickhouse/clickhouse-server:25.8.12.129
export CLICKHOUSE_URL=clickhouse://127.0.0.1:19000/default
export CLICKHOUSE_HTTP_URL=http://127.0.0.1:18123/default
git clone https://github.com/abdulsalamalkhatib96/laravel-go-clickhouse.git
cd laravel-go-clickhouse
go run ./examples/basic
go run ./examples/laravel clickhouse:ping
go run ./examples/laravel clickhouse:migrate:status
```

After startup the first example prints `[42]`. Only run `go run ./examples/laravel clickhouse:migrate` in the disposable database. It creates a journal and example table. Stop the test container with `docker stop analytics-dev`.

## Use in your application

```sh
go get github.com/abdulsalamalkhatib96/laravel-go-clickhouse@v1.0.0
# Optional Laravel adapter
go get github.com/abdulsalamalkhatib96/laravel-go-clickhouse/laravel@v1.0.0
```

Commit go.mod and go.sum to retain the verified version. [Basic](examples/basic/main.go) demonstrates explicit scanning with strict column aliases. [Laravel](examples/laravel/main.go) registers a process-owned manager with laravel.New. In a handler or job using the adapter alias analytics:

```go
c, err := analytics.From(ctx).Connection("reports")
if err != nil {
    return err
}
r, err := c.Query(ctx, "SELECT game_id FROM wager_events WHERE currency = ? LIMIT 50", currency)
if err != nil {
    return err
}
defer r.Close()
for r.Next() {
    var game uint64
    if err := r.Scan(&game); err != nil {
        return err
    }
    // Consume game here.
}
return r.Err()
```

The reporting table is application-owned. [Event ingestion and queries](examples/analytics/events.go) include Decimal(20,6) validation, UTC millisecond times, per-currency rankings, hourly totals and keyset pagination. [Outbox delivery](examples/outbox/consumer.go) demonstrates acknowledgment ordering. Preserve the transactional ledger separately.

## Contracts

- Use one manager per application. Close rows, batches and workers before closing pools. A batch has one owner. Defer Close immediately. Append errors abort it. Send is terminal.
- Inspect failures with errors.Is/As. ErrOutcomeUnknown covers all post-dispatch Exec and Send errors, even engine rejections. Inspect durable state before deciding whether to replay. No retries are implicit.
- Collect checks the ordered column list and delegates native type selection to your scan callback. It closes the result and discards partial output on error. Use Query for streaming.
- Commands require explicit registration. From requires a Laravel application context containing the manager. No automatic migrations, ORM, implicit transactions or default database changes.

[Configuration](docs/configuration.md) · [Architecture](docs/architecture.md) · [Operations](docs/troubleshooting.md) · [Verification](CONTRIBUTING.md) · [Security](SECURITY.md) · [Test results](docs/verification.md) · [License status](LICENSE)

For Testcontainers HTTP fixtures, call `ParseHTTPFixture(f.URL())` before `NewManager`. The fixture parser only accepts a root path and one database parameter. Production URLs still use `ParseURL`. Never log a fixture URL. Code is licensed under [MIT](LICENSE).
