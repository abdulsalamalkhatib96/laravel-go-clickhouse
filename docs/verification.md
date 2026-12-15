# Local verification · 2026-12-15

Linux amd64, Go 1.27.5, ClickHouse 25.8.12.129 (official binary, local loopback). A separate consumer resolved the public module through proxy.golang.org at v0.0.0-20261215081211-b9f1d15e258d and built both example entry points.

- Basic query returned [42]. Laravel ping succeeded. Status changed from 0 of 1 applied to 1 of 1 after the explicit migration command.
- Race-enabled integration passed with native, HTTP and HTTPS proxy transports. Checks include rejection of untrusted TLS and invalid users, cancellation, Decimal(20,6), UUID, DateTime64, arrays, nullable values, duplicate visibility, drift and uncertain DDL.
- An interrupted batch send is simulated at the driver interface. The outbox test fails acknowledgment after a real insert. Process restart is covered below. Replica failover remains outside the tested scope.
- Parser fuzzing completed 74,114 executions in a five-second local run. The initial vulnerability scan on 1.27.4 reported six reachable advisories. After upgrading Go and x/net the scan reported none.

## Ingestion smoke measurement

Five consecutive synchronous batches of 5,000 synthetic events, 100 games, one currency and one timestamp, native LZ4, local MergeTree, default server settings apart from local ports, paths and background_schedule_pool_size=8. AMD EPYC 9V74 guest. The measured mean was 7.89 ms per batch, approximately 633,474 rows/s, 2,793,084 allocated bytes and 60,381 allocations per batch. Input preparation was outside the timer. Repeated data is highly compressible. This short run cannot establish production capacity or p95. Repeat with actual skew, cold and warm aggregates, concurrency, durability settings and failure injection.

## Mixed workload and recovery · 15 December 2026

[Linux service job](https://github.com/abdulsalamalkhatib96/laravel-go-clickhouse/actions/runs/49627374357/job/152838776972) at 1c9953e4a309, ClickHouse 25.8.12.129, native LZ4, synchronous inserts, max_threads auto(4), max_block_size 65409, query cache off. One writer and one concurrent weekly ranking, synthetic input across 14 days. The row rate includes data generation and the worker joining the concurrent reader. Samples are for this workload only.

| Rows per batch | Batches | Rows/s | Insert p95 | Concurrent ranking p95 |
| --- | --- | --- | --- | --- |
| 5,000 | 40 | 421,811 | 12.59 ms | 10.10 ms |
| 20,000 | 40 | 573,540 | 36.24 ms | 18.40 ms |

After abrupt process termination and restart, the first seven-day ranking took 17.01 ms with the OS page cache retained. With 60 warm reads per window, p95 was 12.80 ms for one day and 12.47 ms for one week. All 1,000,000 events reconciled by count, distinct ID and exact decimal sum per currency. All daily and weekly rankings matched the application reference, including signed corrections. A separate 50,000-event fixture retained its confirmed writes and refused an uncertain migration after the restart.

The two client processes peaked at 37,676 and 18,952 KiB RSS. Container CPU counters increased by 2.515 s during ingestion and 3.824 s during reporting. Container memory peaks were 466,030,592 and 420,503,552 bytes, respectively, including other work within each container lifetime. These figures do not establish performance on another host or durability after loss of a machine.

A fresh external module resolved this revision by full SHA, built both example programs, verified module checksums, ran the race-enabled package tests and completed a govulncheck test scan. The publication job repeats resolution, verification and example builds against the release commit.
