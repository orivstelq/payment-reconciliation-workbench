# First reconciliation

Use a fresh, disposable workspace for this exercise. Reports are retained as financial evidence. Keep synthetic records separate from your real installation.

## Start a local workspace

Install Git, Make, OpenSSL and Docker Engine with Compose v2. Use a new directory with port 8074 free. On a Mac, use Docker Desktop only if approved. [Native installation](native-install.md) uses PostgreSQL 18 directly.

```sh
git clone --branch v1.0.1 https://github.com/orivstelq/payment-reconciliation-workbench.git
cd payment-reconciliation-workbench
make configure
docker compose up --build --wait
curl --fail http://127.0.0.1:8074/readyz
```

Open [Recon Workbench](http://127.0.0.1:8074) on this machine. Create the workspace, a unique administrator username and a strong password of at least 14 characters. Keep the generated private .env file. In Access management, create a separate approver for a second person. In a disposable exercise use a second browser profile to experience the checker role.

## Set up accounts and rules

In Accounts & rules, create a legal entity and three source accounts under it.

| Name | Type | Source identifier |
| --- | --- | --- |
| Clearing | Ledger | receivables |
| Processor | Processor | Leave blank |
| Operations bank | Bank | northline-bank-fixture |

Create three USD relationships. For ledger to activity select Clearing and Processor. For activity to payout choose Processor. For payout to bank select Processor and Operations bank. Use the default five-day rules. Under Fee schedules add a capture contract on Processor effective 2026-01-01 with rate 29/1000, fixed 30 minor units and half-up rounding.

## Load the optional synthetic files

Use the four files under `site/sample/` in the checkout. Choose the source, preview each file and confirm separately. No records load automatically.

| File | Source | Format |
| --- | --- | --- |
| [activity.csv](../site/sample/activity.csv) | Processor | Stripe itemized payout reconciliation |
| [payouts.csv](../site/sample/payouts.csv) | Processor | Payout control |
| [bank.xml](../site/sample/bank.xml) | Operations bank | camt.053 |
| [ledger.csv](../site/sample/ledger.csv) | Clearing | Ledger CSV |

In Reconciliation runs, start one run for each relationship in order. Use 2026-01-01 through 2026-02-01 exclusive, UTC. Wait for each to succeed. In Settlements, inspect po_oc_1. A 100.00 USD capture less 3.20 in fees and a 25.00 refund explains the 71.80 deposit. The second payout of 193.90 has no bank movement. Inspect Missing in bank, add a note and propose an adjustment only for a documented reason. The checker can approve or reject. A reversal requires another proposal and check. No journal is posted to an external system.

Under Close management, create the payout-to-bank period from 2026-01-01 until 2026-01-15 exclusive. Prepare it, check readiness and have the independent approver close it. Save the evidence ZIP and retain the audit checkpoint separately. The first statement has no predecessor. Its booked balance check alone cannot establish completeness.

## Investigate and propose a match

Use **Add note or assign** to keep the current owner, select an active operator or administrator, or unassign the finding. Enter a note for every change.

For an open finding with eligible counterpart evidence, choose **Propose manual match**. The original source is the first leg. Search by reference, source identifier or account. Each choice belongs to the same relationship and currency. Its side comes from the source. Enter signed decimal amounts within the displayed capacity. Add a leg for each additional source. Review the difference and document the reason before submitting. An independent approver must check the evidence. A zero difference alone cannot identify the right deposit.

[Inspect the allocation editor](screenshots/manual-allocation.png) · [Review the synthetic proposal](../site/demo.html#approvals/3)

## Verify the sample

Download the [recorded synthetic ZIP](../site/sample/evidence.zip) or use the checked-in copy. The public replay includes additional fee and ambiguity cases after this snapshot. The sample hash below applies only to this archive. For a new close use its own independently retained hash.

```sh
docker compose run --rm --no-deps -v "$PWD/site/sample:/sample:ro" app verify --checkpoint 37904d74c68ec9d962e64f2d437e009e07b7d4a54b11d710a5798a8a7a3ff279 /sample/evidence.zip
```

If startup fails, check `docker compose ps -a`, the available port, and migration status. Keep the original credentials and volume together. For blocked runs, inspect the latest source conflicts, worker status and close state before retrying. Back up before upgrading. See [operations and recovery](operations.md).
