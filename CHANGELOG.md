# Changelog

## v1.0.1

- Simplify setup, sign-in, overview and inspectors. Keep amounts readable and preserve keyboard focus and intentional table scrolling at narrow widths.
- Assign investigations by username and propose signed manual matches using evidence, decimal amounts, remaining capacity and live totals.
- Filter lists on typed PostgreSQL columns. Keep descending keyset order and remove page-only sorting.
- Read readiness from one database snapshot. Clarify when statement discrepancies block close. Recheck stored journal amounts before posting.
- Share the currency precision table, report unsupported codes, enforce CSV size limits through the final flush and handle malformed client addresses and username throttling.
- Keep the v1.0.0 database schema and acceptance criteria. See the [upgrade procedure](docs/operations.md#upgrade) and [regression results](docs/verification.md).

## v1.0.0

- Show signed run exposure, remaining capacity, linked activity, candidate evidence and proposal legs. Support scoped filters and keyboard investigation.
- Compare optional Stripe summary controls and retain hashes, scoped totals and import membership. Balance journal groups after deduplication and flag historical imbalances.
- Require independent review for bank CSV reference corrections, preserve originals and apply approved changes at their audit cutoff. Revalidate proposal scope and exposure.
- Add approval policies by decision type and optional exact-reference rules. Protect closed evidence across relationships sharing capacity.
- Check camt.053 continuity, pending reviews and preparer independence. Include re-exports and report controls, verify decision order and preserve snapshots through reopening.
- Fence concurrent password resets, stream audit verification and bound concurrent investigations. Require migrations through 010.
- Publish the guided synthetic exercise, recorded demo and native distributions with browser assets, checksums and CycloneDX inventories.

## v0.1.0

Initial release of the three-stage reconciliation workbench, source adapters, durable worker, maker-checker decisions and independent evidence-bundle verifier.
