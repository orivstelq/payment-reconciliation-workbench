package reconciliation

import (
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
)

// A label is the complete set of signed legs for one expected decision.
// Zero means the entire case must stay unresolved. No ignored rows.
func TestFrozenSettlementLabels(t *testing.T) {
	tp, fp, fn, unresolved, total := 0, 0, 0, 0, 0
	for _, currency := range []string{"JPY", "USD", "KWD"} {
		for _, scenario := range []struct {
			name        string
			left, right []int64
			match       bool
		}{
			{"exact", []int64{7319}, []int64{7319}, true},
			{"signed", []int64{7300}, []int64{7321, -21}, true},
			{"split", []int64{7359}, []int64{7203, 156}, true},
			{"aggregate", []int64{171, 7168}, []int64{7339}, true},
			{"ambiguous", []int64{7134}, []int64{7134, 7134}, false},
			{"incorrect", []int64{7007}, []int64{7007}, false},
			{"absent", []int64{7012}, nil, false},
			{"late", []int64{7567}, []int64{7567}, false},
			{"isolation", []int64{7619}, []int64{7619, 7619}, false},
			{"exact_only", []int64{7534}, []int64{7151, 383}, false},
			{"short", []int64{7713}, []int64{7712}, false},
			{"incomplete", []int64{7914}, []int64{7914, 310, 209}, false},
		} {
			total++
			rel := domain.Relationship{ID: 7, LeftID: 701, RightID: 702, Kind: domain.PayoutBank, Currency: currency}
			rule := domain.Rule{ID: 42, WindowDays: 4, MaxPool: 12, MaxSubset: 6, Budget: 12000}
			date := time.Date(2026, 3, 11, 0, 0, 0, 0, time.UTC)
			var input []Item
			for side, values := range [][]int64{scenario.left, scenario.right} {
				for _, n := range values {
					row := domain.Evidence{ID: int64(len(input) + 101), AccountID: 701 + int64(side), Currency: currency, Effective: date, Category: "payout_initiated", Reference: "confirmed_17", Net: n, Gross: n}
					if side == 1 {
						row.Category = "bank_credit"
						if n < 0 {
							row.Category = "bank_debit"
						}
					}
					input = append(input, Item{Evidence: row, Remaining: n})
				}
			}
			switch scenario.name {
			case "incorrect":
				input[1].Evidence.Reference = "unrelated_9"
			case "late":
				input[1].Evidence.Effective = date.AddDate(0, 0, 6)
			case "isolation":
				input[1].Evidence.Currency = "EUR"
				input[2].Evidence.AccountID = 703
			case "exact_only":
				rule.ExactOnly = true
			case "incomplete":
				rule.MaxPool = 2
			}
			result := Run(t.Context(), rel, rule, input, date, date.AddDate(0, 0, 15))
			valid := scenario.match && len(result.Matches) == 1 && len(result.Matches[0].Legs) == len(input)
			if valid {
				for i, item := range input {
					side := "left"
					if i >= len(scenario.left) {
						side = "right"
					}
					if !slices.Contains(result.Matches[0].Legs, domain.Leg{EvidenceID: item.Evidence.ID, Units: item.Remaining, Side: side}) {
						valid = false
					}
				}
			}
			if valid {
				tp++
			} else {
				fp += len(result.Matches)
				if scenario.match {
					fn++
				} else if len(result.Matches) == 0 && len(result.Findings) > 0 {
					unresolved++
				}
			}
			if scenario.match != valid || !scenario.match && (len(result.Matches) != 0 || len(result.Findings) == 0) {
				t.Errorf("%s %s: %+v", currency, scenario.name, result)
			}
			for _, b := range result.Balances {
				sum := new(big.Int)
				for _, raw := range []string{b.PriorUnits, b.NewUnits, b.UnresolvedUnits} {
					v, ok := new(big.Int).SetString(raw, 10)
					if !ok {
						t.Fatal(raw)
					}
					sum.Add(sum, v)
				}
				if sum.String() != b.SourceUnits {
					t.Fatal(b)
				}
			}
		}
	}
	t.Logf("cases=%d TP=%d FP=%d FN=%d correctly unresolved=%d", total, tp, fp, fn, unresolved)
	if fp != 0 || tp+unresolved != total {
		t.Fail()
	}
}
