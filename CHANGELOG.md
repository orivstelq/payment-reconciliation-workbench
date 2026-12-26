# Changelog

## v1.0.0

- Show signed exposure per run, transaction capacity, linked lifecycle activity, matching candidates and proposal legs. Filter by account, currency, relationship and UTC range.
- Require independent review for reference-only bank CSV corrections. Retain originals and apply the correction at the approved audit cutoff.
- Add per-decision approver policies and optional exact-reference pairs for ledger and bank reconciliation.
- Check camt.053 continuity, pending reviews and preparer independence at close. Verify decision order in new archives and retain prior snapshots after reopening.
- Add a guided synthetic first reconciliation, a read-only demo and downloadable native packages with checksums and CycloneDX inventories.
- Require migration 010 before starting this version. Back up first and read the [upgrade procedure](docs/operations.md).

- Compare an optional Stripe summary with its itemized report before confirmation. Retain hashes, scoped signed totals and canonical import membership.
- Balance authoritative journal postings after resolving identity conflicts and duplicates. Revalidate proposal scope and exposure when an independent checker acts.
- Protect closed-period evidence across relationships that share allocation capacity. Preserve prior snapshots while including related re-exports and report controls in new snapshots.
- Inspect source rows from the exception queue, filter by relationship and currency, and return to the same working position with the keyboard.
- Fence concurrent password resets, stream audit verification and bound concurrent investigations. See the migration notes in docs/operations.md before upgrading.
- Identify previously accepted unbalanced journal groups on upgrade and block affected new closes. See the [historical journal preflight](docs/legacy-journals.md).
- Package the compiled web application and server together for native self-hosting.

## v0.1.0

Initial release of the three-stage reconciliation workbench, source adapters, durable worker, maker-checker decisions and independent evidence-bundle verifier.
