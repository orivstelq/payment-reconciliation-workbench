# Verification

## v1.0.1 regression record

The [acceptance protocol](acceptance.md) and the 36 original settlement labels are unchanged from v1.0.0. This replay is a regression check. It provides no additional independent accuracy estimate.

On an Apple M2 with PostgreSQL 18.7 and Go 1.27.5 the full run passed 70 top-level tests and two fuzz targets, with 126 named passes including subtests and seeds. The original labels returned 12 correct groups, zero false positives, zero missed groups and 24 correctly unresolved cases. Precision and recall were each 100% on that set only. The signed oracle, database capacity guards, authorization checks and rollback tests passed. Separate fuzz runs exercised 1,827,612 amount and 973,460 bank inputs.

- The 10,080-capture three-stage database regression passed in 6.10 s. Killing a worker before commit and reclaiming the expired lease passed in 20.22 s with one committed result.
- A concurrent test paused verification after its first read, committed an exception on a second connection and checked that only the next verification saw the change. The checker also rejected a malformed stored journal amount and a mismatch with its committed minor units. Neither produced an approval or a journal entry.
- The real browser workflow covered assignment, unassignment, signed capacity, decimal precision, proposal legs, approval separation, keyboard focus, reversal, replay and close. Five scoped axe scans passed. Settlement, exception and transaction inspectors, nested tables and the allocation dialog were checked at 1920, 1440, 1280, 1024, 390 and 375 pixels.
- A restored synthetic database reproduced all 53 audit entries, the audit head and one closed snapshot. The archive verified at sequence 33 using the restored checkpoint. The separately published v1.0.0 demo remains a recording at sequence 32.
- Formatting, vet, race, sqlc generation, TypeScript, lint, production builds, Go module verification, govulncheck and npm audit passed.

[Setup](screenshots/setup.png) · [Overview](screenshots/close-overview.png) · [Settlements](screenshots/settlement-inspector.png) · [Exceptions](screenshots/exception-investigation.png) · [Allocation editor](screenshots/manual-allocation.png) · [Mobile inspector](screenshots/transactions-mobile.png)

### Filtered PostgreSQL queries

Each revision used the seed-42 USD fixture in a fresh schema on the same private PostgreSQL cluster. The fixture has 10,080 captures and 30,602 evidence records. After ANALYZE, discard one warm-up and take five EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON) execution times for each query. The baseline ran the original v1.0.0 SQL through the same instrumentation. Times below are median / nearest-rank p95 in milliseconds. With five observations p95 is the maximum. These exclude planning, network and UI time.

| Query, 50-row limit | Returned | v1.0.0 | v1.0.1 |
| --- | ---: | ---: | ---: |
| Processor events, USD, Jan 5–12 UTC exclusive | 50 | 385.922 / 387.298 | 3.263 / 3.918 |
| Processor events, USD, ID below 9800 | 50 | 133.232 / 133.666 | 0.248 / 0.267 |
| Open payout-to-bank exceptions, USD | 1 | 1.969 / 2.072 | 0.020 / 0.023 |
| Processor payouts, USD, Jan 5–12 UTC exclusive | 3 | 255.994 / 260.127 | 8.088 / 8.286 |

Typed filters let PostgreSQL discard rows before constructing JSON or computing payout subqueries. In the last measured payout plan, shared buffer hits fell from 241,766 to 7,584. Existing indexes supported these plans. The timed queries had no free-text term. Free-text search still scans the serialized response to preserve matching on nested fields. Costs vary with selectivity, history and cache state.

To capture the current plans on a disposable database with WORKBENCH_TEST_DATABASE set, run the following.

```sh
WORKBENCH_SCENARIO_TEST=1 WORKBENCH_LIST_PLANS=1 go test ./internal/storage -run '^TestPostgresGeneratedThreeStageReconciliation$' -count=1 -v
```

## Historical v1.0.0 release evidence

The [frozen protocol](acceptance.md) and independent settlement labels were committed in 5629715. The local final code run at c82bcb5 used Go 1.27.5, PostgreSQL 18.7 and native Chromium on Apple Silicon. Run the following against a dedicated disposable database. The two optional integration cases use real worker leases and database writes.

```sh
WORKBENCH_SCENARIO_TEST=1 WORKBENCH_RECOVERY_TEST=1 go test -count=1 -json ./cmd/... ./internal/... ./migrations/...
make checks
make race
```

- 63 top-level tests and two fuzz targets passed, including 119 named passes when counting subtests and seed cases. Both eight-second fuzz sessions passed with 1,765,626 amount executions and 711,483 bank executions. The exhaustive small signed-subset oracle and real SQL allocation constraints passed.
- All 36 labeled scenarios were scored. Twelve true positive groups, zero false positives, zero false negatives and 24 correctly unresolved cases give 100% precision and 100% recall on these settlement labels. The negative cases include ambiguous, insufficient, conflicting, out-of-window, cross-account and cross-currency evidence. The score does not estimate performance on arbitrary real exports. Parser, fee, refund, reversal, rollup and close regressions are separate checks.
- One real browser workflow covers clean bootstrap, role, CSRF and origin denials, configuration, import, matching, approval policy, fee variance, ambiguous proposed legs, a reviewed source correction, late evidence, close and replay. Four application axe scans and the public site checks at 1440 and 390 pixels returned no scoped violations. See [CI for the release](https://github.com/orivstelq/payment-reconciliation-workbench/pull/2/checks) for Compose, Linux packaging and dependency checks.
- The subprocess test killed the first worker at the commit lock. Recovery after the actual lease took 20.057 seconds and produced one match, two legs and one completion. A cancelled job could not commit. A PostgreSQL custom-format backup restored to a second database passed restricted-role readiness and reproduced the audit head at sequence 47 and the closed snapshot. Reopening and re-closing in a separate test retained the prior ZIP byte for byte.
- Go module verification, govulncheck, npm audit and redacted Gitleaks scans passed. Package creation checks module checksums and requires dependency notices. Security checks cover this revision and scan date only.

### v1.0.0 native PostgreSQL measurements

Five independent schema runs each on the same M2 host and private socket cluster. Baseline 8cc2eef preceded the continuity merge. Candidate 2a29cad contains the release matching and import paths. Times below are median / nearest-rank p95 in milliseconds. With five trials the latter is the maximum. The rows are independent summaries. The whole scenario includes generation and fixture checks. Import rows include parsing, preview staging and confirmation. Stage times include queue, claim, computation and commit.

| Measurement | Before | After |
| --- | ---: | ---: |
| 10,080 captures across three stages | 6040 / 6290 | 6030 / 6180 |
| Stripe import | 642 / 705 | 714 / 739 |
| Ledger import | 1247 / 1325 | 1325 / 1388 |
| Payout controls | 2.98 / 3.28 | 2.96 / 3.19 |
| Bank import | 2.62 / 2.74 | 3.21 / 3.40 |
| Ledger to processor | 2322 / 2441 | 2230 / 2322 |
| Activity to payout | 1560 / 1676 | 1577 / 1630 |
| Payout to bank | 89 / 95 | 74 / 75 |
| Separate 10,000-row bank confirmation transaction | 473 / 1127 | 496 / 517 |

Median confirmation throughput fell from 21,148 to 20,179 rows/s. Maximum reported resident set size for the Go command was 207,175,680 bytes before and 208,814,080 after, excluding PostgreSQL. End-to-end differences were small relative to run variation. No general speedup is inferred.

With WORKBENCH_TIMINGS=1, a separate 10,080-capture run measured Stripe and ledger parsing at 24.38 and 41.57 ms, confirmation at 582 and 1148 ms, and three sequential jobs in 3.96 s. Five operations on that fixture gave historical ledger replay 220.65 / 362.62 ms, first 50 open exceptions 1.60 / 2.16 ms and audit verification 0.160 / 0.481 ms. Twenty separate CLI processes verified the small recorded ZIP with an external checkpoint in 6.51 / 7.44 ms including startup. WORKBENCH_LARGE_SCENARIO=1 with WORKBENCH_SCENARIO_TEST=1 changes the scale fixture to 40 days. One run passed in 10.12 seconds with 16,800 captures, 17,080 activity rows, 33,840 ledger postings, 40 payout controls and 42 bank movements.

## Archived development and earlier release records

The first release covers the documented import formats, three reconciliation relationships, independent financial decisions, read-only replay, and close evidence. See the [acceptance protocol](acceptance.md) and [known limitations](financial.md#known-limitations).

## Browser workflow

Playwright ran against PostgreSQL 18.6 and the real HTTP server on macOS. The test sets up a blank workspace, configures the accounts and fee contract, imports Stripe itemized activity, payout controls, ledger journals, and bank evidence, and checks duplicate-file handling. It reconciles all three relationships, reviews a payout, investigates an exception, posts and reverses an adjustment through an independent approver, compares rules in replay, closes an eligible period, and downloads a bundle verified by the CLI. It imports late evidence and compares the resulting archive with the original closed snapshot. The fixture is entirely synthetic. The suite checks keyboard interaction, horizontal overflow, and axe WCAG 2/2.1 A and AA violations at 1440 and 390 pixels.

- [Close overview](screenshots/close-overview.png)
- [Settlement inspector](screenshots/settlement-inspector.png)
- [Exception investigation](screenshots/exception-investigation.png)
- [Mobile transaction inspector](screenshots/transactions-mobile.png)

## Statement continuity

Use a disposable PostgreSQL owner connection for `WORKBENCH_TEST_DATABASE`. The storage test migrates its own schema, confirms synthetic XML in reverse order and checks a signed USD match (−9.00 to −9.00) and mismatch (−8.00 to −11.00). It also checks missing sequence data, a legacy report, exact file deduplication, an ambiguous re-export and repeated reads without financial or audit writes.

```sh
go test ./internal/ingestion ./internal/storage -run 'Continuity|StatementBalance|CAMTBooked' -count=1 -v
```

For the browser workflow, run `make build` and use a separate empty database for `DATABASE_URL`. Run `bin/reconcile migrate` and `bin/reconcile serve`, then run `make e2e` in another terminal with Playwright Chromium installed. Set `WORKBENCH_URL` to the server origin when overriding the default. The browser checks an indeterminate first statement, imports its predecessor after close and verifies the 100.00 USD boundary. The following statement shows a −1.00 USD mismatch. It compares the downloaded ZIP byte for byte with the original verified archive.

## Generated PostgreSQL scenario

The generated scenario ran on the Ubuntu GitHub Actions runner using PostgreSQL 18.6 and Go 1.27.5. The USD data contains 10,080 charges, 168 partial refunds, 24 payout controls, and 26 bank movements, including split deposits. The workflow imports four source files and runs the ledger-to-activity, activity-to-payout, and payout-to-bank stages through the worker. It compares the signed payout units, missing ledger records, missing deposits, and fee variances against the generator's source totals. Run the same case with an isolated PostgreSQL owner connection.

```sh
WORKBENCH_SCENARIO_TEST=1 go test ./internal/storage -run '^TestPostgresGeneratedThreeStageReconciliation$' -count=1 -v
```

## In-memory benchmarks

Measured on an Apple M2 MacBook Air with 8 GiB RAM, macOS 27.2.1, and Go 1.27.4. The command took a single timed measurement per case. Bank parsing includes the SHA-256 stream and decimal conversion and discards the emitted evidence. Exact matching includes input ordering, reference indexes, and construction of results and traces. These benchmarks exclude SQL, network transfer, and browser rendering. Allocation figures are total allocated bytes for the operation as reported by Go, not peak resident memory.

```sh
go test ./internal/ingestion ./internal/reconciliation -run '^$' -bench . -benchtime=1x -count=1 -benchmem
```

| Benchmark | Events | Elapsed | Total allocated |
| --- | ---: | ---: | ---: |
| Bank CSV parsing | 10,000 | 7.08 ms | 2.66 MB |
| Bank CSV parsing | 100,000 | 72.36 ms | 26.42 MB |
| Bank CSV parsing | 1,000,000 | 688.91 ms | 264.02 MB |
| Exact matching | 10,000 | 9.83 ms | 36.33 MB |
| Exact matching | 100,000 | 133.55 ms | 429.64 MB |
| Exact matching | 1,000,000 | 2.234 s | 4.34 GB |
| Guarded subset search | 60 | 41.94 ms | 129.48 MB |

The 60-item adversarial subset search returned incomplete and committed no match. The million-event results are microbenchmarks above the configured run limit. A separate on-host PostgreSQL 18.6 confirmation benchmark used Go 1.27.5 and a 10,000-row staged bank preview. The confirmation transaction, including record identity checks, audit append, and evidence inserts, took 641.8 ms (15,581 rows per second) and allocated 115.60 MB in Go. The measurement excludes preview and upload and is a single timed sample. This early benchmark omitted historical replay and audit checks. The v1.0.0 measurements above include both latencies.

```sh
go test ./internal/storage -run '^$' -bench '^BenchmarkConfirmPostgres10k$' -benchtime=1x -count=1 -benchmem
```

Set `WORKBENCH_TEST_DATABASE` to an owner connection for a disposable PostgreSQL instance or database. The benchmark creates and removes its own schema.

## Recovery verification

A native worker test forced an actual SIGKILL while a job held attempt 1 but was waiting to enter the financial commit transaction. A separate process reclaimed the expired lease and completed attempt 2. The database contained one completed-job audit event for that run.

A custom-format dump of the synthetic browser workspace was restored into a separate PostgreSQL database. Readiness passed using the restricted runtime role, and the original and restored audit checkpoints agreed at sequence 30.

## Security and dependency verification

The npm audit returned zero reported vulnerabilities. The initial Go scan identified four reachable standard-library entries with Go 1.27.4. The application and image pins were raised to Go 1.27.5, and the follow-up source scan reported no vulnerabilities. Gitleaks for CI scans repository history. Deployment secrets generated by `make configure` are ignored by Git.

## v0.2.0 candidate on Apple Silicon

The real browser workflow verifies summary mismatch and unverified states, attaches a verified control to an earlier identical file, reloads the batch, inspects source evidence by keyboard, and completes the independent adjustment, reversal and close path. Four axe scans in that workflow reported no violations. The fixtures are synthetic. [Count mismatch with equal monetary totals](screenshots/stripe-summary-mismatch.png) and [linked finding and source](screenshots/exception-investigation.png) show the running application.

Run the suite against a dedicated PostgreSQL 18 instance using WORKBENCH_TEST_DATABASE. The storage tests create private schemas and remove those test schemas when finished. The additional cases cover a previously conflicting upload, a changed column mapping on the same bytes, explicit versus unknown re-export membership, idempotent attachment at the 16-control ceiling, and preservation of the historical close ZIP. The session race test pauses a verified login at the writer lock, changes the stored credential and confirms no session is issued.

The 10,080-capture native scenario imported 10,248 activity records, 20,304 ledger postings, 24 payouts and 26 bank entries, then checked all three reconciliation stages against generated controls. The run took 6.50 seconds with Go 1.27.5 and PostgreSQL 18.7 on an 8 GiB Apple M2 Mac. Maximum resident set size reported by time for the Go command was 203,096,064 bytes; that figure excludes the separate database server.

The existing 10,000-row confirmed bank import benchmark was repeated three times per revision using fresh schemas in the same local PostgreSQL cluster. Median throughput was 17,695 rows/s at v0.1.0 and 18,916 rows/s in the development candidate. The single-run bank parser microbenchmark at one million rows changed from 0.657 s to 0.719 s. Exact matching at one million events changed from 2.273 s to 2.831 s and allocated about 4.44 GB total in both runs. These are observations under local load. No causal speedup is claimed. The million-row cases exclude PostgreSQL and exceed supported operational run limits.
