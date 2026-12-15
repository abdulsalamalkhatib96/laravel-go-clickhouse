# Security

Report vulnerabilities privately to the repository owner using GitHub private vulnerability reporting when enabled. Omit production secrets, personal data and raw payment information. Include the affected commit, Go and server versions and a minimal synthetic reproduction.

Use TLS and least-privilege server profiles. Protect query logs. Wrapper limits are guardrails for trusted application SQL. Restrict raw driver access. Keep Go patched and rerun govulncheck after dependency changes. Development snapshots have no guaranteed support window.
