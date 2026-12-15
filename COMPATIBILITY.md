# Compatibility

| Component | Pinned baseline | Evidence |
| --- | --- | --- |
| Go | 1.27.5 | Linux amd64 tests and Darwin arm64 cross-build |
| Laravel Go | go.laravel.com v0.3.0 | Clean app construction, package registration, service lookup and CLI |
| Driver | github.com/ClickHouse/clickhouse-go/v2 v2.52.0 | Native LZ4 batches, native/HTTP reads and HTTPS proxy |
| Server | 25.8.12.129 | Local Linux official binary |
| Decimal / UUID | shopspring/decimal v1.6.0, google/uuid v1.6.0 | Typed round trips |

The framework's [tagged module](https://github.com/laravel/go-framework/blob/v0.3.0/go.mod) declares go.laravel.com. The adapter follows its [package documentation](https://github.com/laravel/go-framework/blob/v0.3.0/docs/packages.md). It remains experimental. The core does not import Laravel. No other framework or server version is certified.

The HTTPS fixture terminates TLS at a local test proxy and forwards to real ClickHouse. It covers trust and rejection. Native TLS, HTTP batch writes, clustered DDL and production load remain unverified. Darwin cross-compilation does not exercise the macOS runtime. Check Actions for hosted job status.

For upgrades pin a commit, compare go.mod and the changelog, build both examples in a clean module, rerun real-server tests in staging and compare counts and exact totals before rollout. Retain the prior binary and leave applied migration history intact.

## Recovery and throughput checks

The Linux integration job uses the job's own disposable server. It writes ten batches of 5,000 synthetic events, records an uncertain migration, verifies the totals, kills that server process and starts the same container. A new client must read 50,000 unique events totaling exactly 61,728.350000 and refuse to replay the uncertain migration. A missing journal, a second attempt at the failed DDL or duplicated writes fail the test. The benchmark reports three samples of ten 5,000-row inserts on that runner. These checks cover one local server and acknowledged writes. Measure the intended deployment separately for power loss, in-flight writes, replicas, production load and latency.

The same CI service also runs a mixed workload with one million unique events over fourteen days. It times 40 inserts of 5,000 rows and 40 of 20,000 rows. Each insert overlaps a weekly ranking request on the same pool. Generation, reconciliation and transport have distinct costs. The reported row rate includes input preparation and the concurrent request. Signed adjustments, uneven game popularity, late arrivals and three currencies are represented. Every post-restart ranking is checked against an integer reference calculation with independent UTC date filtering. Per-currency counts, unique IDs and fixed-point sums must match. The first report measures a restarted server with the OS page cache retained. Warm p95 uses 60 requests per window. The job logs client CPU and peak RSS, container CPU counters and the container memory high-water mark. The latter includes other tests in that service lifetime. No absolute latency threshold is portable across CI hosts.
