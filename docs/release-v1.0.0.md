# v1.0.0 · ClickHouse analytics core

The stable public contract covers the root connection, query and batch API, bounded ingestion and the forward-only schema journal. The Laravel Go v0.3.0 integration remains experimental. Examples and test helpers are outside the stable API.

Install with `go get github.com/abdulsalamalkhatib96/laravel-go-clickhouse@v1.0.0` on Go 1.27.5 or a newer supported patch. Review connection permissions and timeouts. Keep the prior application binary available during upgrades. No migration is applied at registration. A failed scan now marks its completion event as failed.

The service matrix covers ClickHouse 25.8.12.129 on Linux, native LZ4 inserts, native and HTTP reads and a local HTTPS test proxy. The mixed-workload test reconciles one million synthetic events over a process restart. Validate the workload on the target deployment. No claim is made for distributed DDL, replicated failover, native TLS interoperability, HTTP batches or exactly-once delivery.

See [measurements](https://github.com/abdulsalamalkhatib96/laravel-go-clickhouse/blob/v1.0.0/docs/verification.md), [operations](https://github.com/abdulsalamalkhatib96/laravel-go-clickhouse/blob/v1.0.0/docs/troubleshooting.md) and [review boundaries](https://github.com/abdulsalamalkhatib96/laravel-go-clickhouse/blob/v1.0.0/SECURITY.md). The repository code uses the MIT license. Dependencies retain their own licenses.
