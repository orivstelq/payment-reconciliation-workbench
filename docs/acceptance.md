# 1.0 acceptance protocol

Freeze this protocol and TestFrozenSettlementLabels before the final evaluation. Use the same commit for the scored rerun. Keep the seed-42 scale generator and interactive sample separate from these labels.

* Score 12 settlement scenarios in each of JPY, USD and KWD. Four known groups per currency require exactly the right IDs, sides and signed units. Eight negative cases per currency must produce findings and zero decisions. Count every scenario. Report precision TP/(TP+FP), recall TP/(TP+FN) and the complete unresolved count. Abstention on a positive is a false negative. Wrong legs are false positives and miss the expected group.
* Require zero false positives, zero missed positive groups, all 24 negative cases unresolved, equality of source and signed allocation plus remainder for each side and sign, and no capacity or account leakage. The labeled rates apply only to this set.
* Also require every adapter regression, exhaustive small subset oracle, amount and bank fuzz targets, all PostgreSQL constraints and migration tests, the 10,080-capture scenario, worker recovery, backup restore, browser workflow and external checkpoint verification. No unauthorized writes, duplicate effects or changed historical closes are acceptable.
* Require clean formatting, vet, race, frontend types, lint, production builds, dependency, license and secret checks, real Compose CI, keyboard and axe checks and static demo navigation before a stable tag. Keep prior release assets intact. No forced update or CI override.
