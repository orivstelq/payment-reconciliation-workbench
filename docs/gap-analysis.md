# Operator workflow review

Public documentation, screenshots and product pages informed this review. It does not measure private product behavior or comparative performance.

| Public reference | Workbench gap | Acceptance action |
| --- | --- | --- |
| [Modern Treasury manual reconciliation](https://docs.moderntreasury.com/payments/docs/exception-handling-manual-reconciliation) | An operator choosing partial legs needs evidence and remaining amounts at hand. | Show stage capacity, source links and signed legs. Keep manual proposals subject to an independent checker. |
| [Hyperswitch reconciliation](https://hyperswitch.io/reconciliation) | A successful job count hides missing settlement evidence. | Put the last run’s source and outstanding amounts together and trace individual payouts to bank and activity. |
| [BlackLine transaction matching](https://www.blackline.com/products/financial-close/transaction-matching/) | Analysts need to separate review work from close readiness. | Filter exceptions, retain assignment and notes, show policy and require live close checks before snapshot creation. |
| [Stripe payout reconciliation](https://docs.stripe.com/reports/payout-reconciliation) | Payout composition and file coverage answer different questions. | Display signed breakdown, independent count and optional summary checks. Keep unattributed manual and instant payouts out of automatic rollup. |
| [Adyen sales to payouts](https://docs.adyen.com/reporting/sales-and-payouts-dashboard) and [settlement reporting](https://docs.adyen.com/reporting/settlement-reconciliation/) | A source list needs account and date context before drilling into a batch. | Add UTC filters, event-level gross, fees and net, batch and bank detail. Never aggregate currencies or guess FX. |

For onboarding, keep the first installation empty, provide explicit synthetic files and a guided first pass, and offer read-only recorded results separately. Limit the correction path to verifiable reference-only changes. Require a separate controlled accounting investigation for amount or identity conflicts.
