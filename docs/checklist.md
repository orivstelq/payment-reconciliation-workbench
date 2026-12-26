# Implementation checklist

- [x] Inspect workspace, tooling, and GitHub namespace
- [x] Research source semantics, reconciliation, accounting, and PostgreSQL
- [x] Implement exact amounts, canonical evidence, and PostgreSQL constraints
- [x] Implement and exercise the core file import, matching, and worker workflows
- [x] Implement the exception, approval, journal, and compensating reversal workflows
- [x] Implement read-only replay and independently verifiable close snapshots
- [x] Build the React workbench, deployment files, and operational documentation
- [x] Exercise the complete core workflow in a browser with a real database
- [x] Verify signed run balances, versioned fees and calendars, payout status review, and independent close-bundle verification
- [x] Exercise the 10,080-capture fixture across all three relationships in PostgreSQL
- [x] Review the supported workflows independently and resolve the acceptance findings

- [x] Review reference-only bank CSV corrections with independent approval and cutoff replay
- [x] Verify policy routing, repeated close snapshots and process termination during commit
- [x] Inspect the recorded demo at desktop and mobile widths and verify its evidence download

The [acceptance protocol](acceptance.md) defines the release gates. General evidence replacement, full provider progression and cross-period restatement remain outside this release. See the [supported financial scope](financial.md#known-limitations).
