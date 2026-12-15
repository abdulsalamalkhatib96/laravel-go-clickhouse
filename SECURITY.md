# Security

Report vulnerabilities privately to the repository owner using GitHub private vulnerability reporting when enabled. Omit production secrets, personal data and raw payment information. Include the affected commit, Go and server versions and a minimal synthetic reproduction.

Use TLS and least-privilege server profiles. Protect query logs. Wrapper limits are guardrails for trusted application SQL. Restrict raw driver access. Keep Go patched and rerun govulncheck after dependency changes. Report the exact tag or commit and the affected transport.

## v1 review boundaries

The internal review covered the public configuration, execution, result, ingestion, journal and adapter paths on the single-server profile. Remote pools require TLS with verified server names. Plaintext is limited to local development. Treat all connection configuration as trusted. Reject unexpected destinations before constructing a pool. Pool diagnostic formatting and JSON omit credentials. Driver errors and user-supplied callbacks are outside that redaction boundary.

The query interface accepts trusted SQL. Bind data arguments, allowlist all identifiers, and enforce database grants and resource profiles independently of wrapper limits. Review changes to Native calls separately. The CLI passes a generic error back to the operator. Provision separate accounts for reads, writes and migrations, with an external deployment lock. A result scan failure now marks the completion event as failed without sending the SQL or input to the observer.

The ingestion queue stores volatile data. Keep durable source receipts, handle unknown outcomes by reconciliation and do not automatically replay insert or DDL failures. Stop producers before draining. The verification record describes the scope of the service tests. This review is internal and does not include an independent audit, deployment policy, power-loss tests, replica failover or a production certificate chain.
