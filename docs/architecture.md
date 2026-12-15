# Architecture and correctness

NewManager opens a driver pool per name and closes earlier pools if setup fails. Ping explicitly checks availability. Register attaches an existing manager. The process owner handles startup failures and shutdown. Stop accepting work, drain workers, close rows and batches, close the Laravel app, then close the manager. Keep request contexts local.

Use separate reporting, ingestion and deploy identities. Only pass trusted SQL templates and allowlisted identifiers. Bind values. Use the native driver with explicit DTOs for complex tuples, maps and nullable fields. Validate scale, range and timestamps before append. The raw driver can convert types. The analytics example restricts monetary values to fixed point strings with at most 14 integer and 6 fractional digits.

## Delivery

Use ingest.New with an explicit queue capacity, maximum batch length, timer and flush callback. Start around 5,000 rows and benchmark on representative data. Limit payload size separately. The worker keeps a queue plus one active batch. Blocked producers also consume memory. Bound producer concurrency. Submit transfers immutable data and returns a buffered receipt. Collect receipts independently to allow batching. A flush callback must respect cancellation and cannot retain its slice. Close waits for draining or cancels on deadline. Check each receipt for the actual outcome.

The queue is volatile. Persist source events and stable IDs in an OLTP outbox in the same transaction as the ledger update. Lease before submission and acknowledge only after confirmed synchronous ingestion under your server's durability settings. A crash between write and acknowledgment can create duplicates. On restart reconcile expired leases by event ID and immutable payload against a consistent source snapshot. Escalate conflicting payloads and uncertain replicas. Replay confirmed gaps only. MergeTree ordering provides no uniqueness. No exactly-once or token deduplication guarantee.

## Reporting

Compute local calendar boundaries before converting to UTC half-open ranges. Recompute affected historical windows for late events and signed corrections with new IDs. Track a source watermark, reconcile counts, unique IDs and exact totals by currency, and publish only reconciled snapshots. Preserve FX source, timestamp and version for converted reports. Rankings assume a reconciled input. The keyset example requires a unique cursor within each filtered stream.

## Migrations

Run one deployment-controlled writer with an external lock, one ordered plan per database. Use immutable increasing versions and one reviewed DDL statement per entry. Database must match the pool. The runner trusts SQL and cannot restrict qualified names. Grant narrowly. Explicitly review ON CLUSTER statements. The append-only journal records applying then applied or uncertain. Neither DDL nor the journal is transactional. Status counts the verified prefix and never writes. No rollback runs automatically.
