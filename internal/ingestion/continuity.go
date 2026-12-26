package ingestion

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/money"
)

type Statement struct {
	AccountID int64
	ImportID  int64
	Digest    string
	Balance   StatementBalance
	Source    StatementSource
}

type Continuity struct {
	Discrepancy bool `json:",omitempty"`
	Current     Statement
	Previous    *Statement `json:",omitempty"`
	Status      string
	Reason      string
	Difference  string `json:",omitempty"`
}

type candidate struct {
	Statement
	from, to          time.Time
	electronic, legal uint64
	currency          string
	issue             string
	conflict          bool
}

func sequence(value string) uint64 {
	if !sequencePattern.MatchString(value) {
		return 0
	}
	n, _ := strconv.ParseUint(value, 10, 64) // At most 18 decimal digits.
	return n
}

func atBoundary(date string, boundary time.Time) bool {
	return date == boundary.Format(time.DateOnly) || instant(date).Equal(boundary)
}

func (c candidate) problem() string {
	b, s := c.Balance, c.Source
	_, supported := money.Exponent(b.Currency)
	switch {
	case b.Status != "verified":
		return "A verified full statement is required. " + b.Reason
	case s.Issue != "":
		return s.Issue
	case !supported || (s.EntryCurrency != "" && s.EntryCurrency != b.Currency) || (s.AccountCurrency != "" && s.AccountCurrency != b.Currency):
		return "Incompatible statement currency."
	case s.Statement != b.Statement || s.ID == "" || s.ID == "NOTPROVIDED":
		return "No reliable statement identifier."
	case c.electronic == 0 || (s.Legal != "" && c.legal == 0):
		return "Missing electronic or invalid statement sequence."
	case c.from.IsZero() || !c.to.After(c.from):
		return "A complete, increasing reporting period with time zones is required."
	case !atBoundary(s.OpeningDate, c.from) || !atBoundary(s.ClosingDate, c.to):
		return "Booked balance dates do not agree with the reporting period."
	}
	return ""
}

// CheckContinuity expects the complete confirmed history, including ambiguous
// statements. No import order, entry order or balance amount resolves a tie.
func CheckContinuity(statements []Statement) []Continuity {
	groups := make([]candidate, 0, len(statements))
	for _, st := range statements {
		s := st.Source
		c := candidate{
			Statement: st, from: instant(s.From), to: instant(s.To),
			electronic: sequence(s.Electronic), legal: sequence(s.Legal),
		}
		// Incomplete controls can still make another statement ambiguous.
		// Only the verified balance currency can authorize a comparison.
		c.currency = cmp.Or(st.Balance.Currency, s.EntryCurrency, s.AccountCurrency)
		c.issue = c.problem()
		groups = append(groups, c)
	}
	slices.SortFunc(groups, func(a, b candidate) int {
		return cmp.Or(cmp.Compare(a.AccountID, b.AccountID), cmp.Compare(a.currency, b.currency),
			a.from.Compare(b.from), cmp.Compare(a.Digest, b.Digest), cmp.Compare(a.Balance.Statement, b.Balance.Statement))
	})
	results := make([]Continuity, 0, len(groups))
	for len(groups) > 0 {
		n := 1
		for n < len(groups) && groups[n].AccountID == groups[0].AccountID && groups[n].currency == groups[0].currency {
			n++
		}
		scope := groups[:n]
		markAmbiguity(scope)
		for i := range scope {
			results = append(results, compare(scope, i))
		}
		groups = groups[n:]
	}
	return results
}

func markAmbiguity(scope []candidate) {
	ids := map[string]int{}
	electronic, legal := map[uint64]int{}, map[uint64]int{}
	for _, c := range scope {
		ids[c.Source.ID]++
		electronic[c.electronic]++
		legal[c.legal]++
	}
	// The furthest ending period also catches overlaps nested inside longer ones.
	var furthest *candidate
	for i := range scope {
		c := &scope[i]
		if c.issue == "" && (ids[c.Source.ID] > 1 || electronic[c.electronic] > 1 || (c.legal != 0 && legal[c.legal] > 1)) {
			c.conflict = true
			c.issue = "Repeated statement identifier or sequence number."
		}
		if c.from.IsZero() || !c.to.After(c.from) {
			continue
		}
		if furthest != nil && c.from.Before(furthest.to) {
			c.conflict, furthest.conflict = true, true
			const overlap = "Overlapping reporting periods."
			c.issue = cmp.Or(c.issue, overlap)
			furthest.issue = cmp.Or(furthest.issue, overlap)
		}
		if furthest == nil || c.to.After(furthest.to) {
			furthest = c
		}
	}
}

func compare(scope []candidate, i int) Continuity {
	next := &scope[i]
	result := Continuity{Current: next.Statement, Discrepancy: next.conflict, Status: "indeterminate", Reason: next.issue}
	if next.issue != "" {
		return result
	}
	if i == 0 {
		result.Reason = "No earlier statement for this account and currency."
		return result
	}
	prev := &scope[i-1]
	switch {
	case prev.issue != "":
		result.Reason = "Earlier statement cannot establish continuity. " + prev.issue
	case !prev.to.Equal(next.from):
		result.Discrepancy = true
		result.Reason = "Reporting periods do not touch."
	case next.electronic != prev.electronic+1:
		result.Discrepancy = true
		result.Reason = "Electronic sequence numbers are not consecutive."
	case (next.legal != 0 || prev.legal != 0) && (prev.legal == 0 || next.legal != prev.legal+1):
		result.Discrepancy = true
		result.Reason = "Legal sequence numbers are incomplete or inconsistent."
	default:
		result.Previous = &prev.Statement
		closing, err1 := strconv.ParseInt(prev.Balance.Closing, 10, 64)
		opening, err2 := strconv.ParseInt(next.Balance.Opening, 10, 64)
		difference, err := money.Sub(opening, closing)
		if err1 != nil || err2 != nil || err != nil {
			result.Reason = "Balance or difference outside the signed 64-bit minor-unit range."
			return result
		}
		result.Difference = strconv.FormatInt(difference, 10)
		result.Status = "verified"
		result.Reason = "Consecutive statements with equal booked balances."
		if difference != 0 {
			result.Status = "mismatch"
			result.Reason = "Opening booked balance differs from the previous closing balance."
		}
	}
	return result
}
