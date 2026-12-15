# Local verification · 2026-12-15

Linux amd64, Go 1.27.5, ClickHouse 25.8.12.129 (official binary, local loopback). A separate consumer resolved the public module through proxy.golang.org at v0.0.0-20261215081211-b9f1d15e258d and built both example entry points.

- Basic query returned [42]. Laravel ping succeeded. Status changed from 0 of 1 applied to 1 of 1 after the explicit migration command.
- Race-enabled integration passed with native, HTTP and HTTPS proxy transports. Checks include rejection of untrusted TLS and invalid users, cancellation, Decimal(20,6), UUID, DateTime64, arrays, nullable values, duplicate visibility, drift and uncertain DDL.
- An interrupted batch send is simulated at the driver interface. The outbox test fails acknowledgment after a real insert. Process-kill and replica failover tests remain open.
- Parser fuzzing completed 74,114 executions in a five-second local run. The initial vulnerability scan on 1.27.4 reported six reachable advisories. After upgrading Go and x/net the scan reported none.

## Ingestion smoke measurement

Five consecutive synchronous batches of 5,000 synthetic events, 100 games, one currency and one timestamp, native LZ4, local MergeTree, default server settings apart from local ports, paths and background_schedule_pool_size=8. AMD EPYC 9V74 guest. The measured mean was 7.89 ms per batch, approximately 633,474 rows/s, 2,793,084 allocated bytes and 60,381 allocations per batch. Input preparation was outside the timer. Repeated data is highly compressible. This short run cannot establish production capacity or p95. Repeat with actual skew, cold and warm aggregates, concurrency, durability settings and failure injection.
