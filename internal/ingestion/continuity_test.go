package ingestion

import (
	"strings"
	"testing"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
)

func TestContinuityRequiresCompatibleSourceEvidence(t *testing.T) {
	a := Statement{AccountID: 1, ImportID: 2, Balance: StatementBalance{Statement: 1, Status: "verified", Currency: "USD", Closing: "-50"},
		Source: StatementSource{Statement: 1, ID: "a", Electronic: "09", Legal: "19", From: "2026-01-01T00:00:00Z", To: "2026-01-02T00:00:00Z", OpeningDate: "2026-01-01", ClosingDate: "2026-01-02"}}
	b := Statement{AccountID: 1, ImportID: 1, Balance: StatementBalance{Statement: 1, Status: "verified", Currency: "USD", Opening: "-50"},
		Source: StatementSource{Statement: 1, ID: "b", Electronic: "10", Legal: "20", From: "2026-01-02T01:00:00+01:00", To: "2026-01-03T01:00:00+01:00", OpeningDate: "2026-01-02T00:00:00Z", ClosingDate: "2026-01-03"}}
	if got := CheckContinuity([]Statement{b, a}); got[1].Status != "verified" || got[1].Difference != "0" || got[1].Previous.ImportID != 2 {
		t.Fatal(got)
	}
	for name, change := range map[string]func(*Statement){
		"different account":             func(c *Statement) { c.AccountID++ },
		"different currency":            func(c *Statement) { c.Balance.Currency = "EUR" },
		"inconsistent account currency": func(c *Statement) { c.Source.AccountCurrency = "EUR" },
		"placeholder ID":                func(c *Statement) { c.Source.ID = "NOTPROVIDED" },
		"missing statement id":          func(c *Statement) { c.Source.ID = "" },
		"duplicate id":                  func(c *Statement) { c.Source.ID = "a" },
		"sequence gap":                  func(c *Statement) { c.Source.Electronic = "11" },
		"sequence reset":                func(c *Statement) { c.Source.Electronic = "1" },
		"duplicate numeric sequence":    func(c *Statement) { c.Source.Electronic = "9" },
		"inconsistent legal sequence":   func(c *Statement) { c.Source.Legal = "21" },
		"incomplete legal sequence":     func(c *Statement) { c.Source.Legal = "" },
		"oversized sequence":            func(c *Statement) { c.Source.Electronic = "18446744073709551616" },
		"no period":                     func(c *Statement) { c.Source.From = ""; c.Source.To = "" },
		"local timestamp":               func(c *Statement) { c.Source.From = "2026-01-02T00:00:00" },
		"precision loss":                func(c *Statement) { c.Source.From = "2026-01-02T00:00:00.0000000001Z" },
		"gap":                           func(c *Statement) { c.Source.From = "2026-01-02T00:00:01Z"; c.Source.OpeningDate = "2026-01-02" },
		"overlap":                       func(c *Statement) { c.Source.From = "2026-01-01T23:59:59Z"; c.Source.OpeningDate = "2026-01-01" },
		"reversed period":               func(c *Statement) { c.Source.To = c.Source.From },
		"contradictory date":            func(c *Statement) { c.Source.ClosingDate = "2026-01-08" },
		"partial":                       func(c *Statement) { c.Balance.Status = "unverified" },
		"missing":                       func(c *Statement) { c.Balance.Status = "missing" },
		"failed arithmetic":             func(c *Statement) { c.Balance.Status = "mismatch" },
		"overflow":                      func(c *Statement) { c.Balance.Opening = "9223372036854775807" },
	} {
		t.Run(name, func(t *testing.T) {
			c := b
			change(&c)
			for _, item := range CheckContinuity([]Statement{c, a}) {
				if item.Status != "indeterminate" || item.Difference != "" || item.Reason == "" {
					t.Fatal(item)
				}
			}
		})
	}
	// An overlap can invalidate an otherwise unique boundary on either side.
	outer := a
	outer.Source.ID = "outer"
	outer.Source.Electronic = "8"
	outer.Source.Legal = "18"
	outer.Source.From = "2025-12-31T00:00:00Z"
	outer.Source.To = "2026-01-04T00:00:00Z"
	outer.Source.OpeningDate = "2025-12-31"
	outer.Source.ClosingDate = "2026-01-04"
	for _, item := range CheckContinuity([]Statement{a, b, outer}) {
		if item.Status != "indeterminate" || !strings.Contains(item.Reason, "Overlapping") {
			t.Fatal(item)
		}
	}
}

func TestCAMTContinuityMetadata(t *testing.T) {
	const header = `<Document xmlns="` + camtNamespace + `"><BkToCstmrStmt><Stmt><Id>statement1</Id><ElctrncSeqNb>7</ElctrncSeqNb>
 <FrToDt><FrDtTm>2026-01-01T00:00:00Z</FrDtTm><ToDtTm>2026-01-02T00:00:00Z</ToDtTm></FrToDt>`
	const body = `<Acct><Id><IBAN>acct</IBAN></Id></Acct>
 <Ntry><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts>
 <BookgDt><Dt>2026-01-01</Dt></BookgDt></Ntry></Stmt></BkToCstmrStmt></Document>`
	for _, xml := range []string{
		header + "<Id>statement2</Id>" + body,
		header + "<ElctrncSeqNb>8</ElctrncSeqNb>" + body,
		header + "<CpyDplctInd>DUPL</CpyDplctInd>" + body,
		header + "<FrToDt/>" + body,
		header + strings.Replace(body, "2026-01-01", "2026-02-02", 1),
		strings.Replace(header, "statement1", "sensitive free text", 1) + body,
	} {
		report, err := Parse(strings.NewReader(xml), Profile{Format: "camt053", AccountRef: "acct"}, 10, func(domain.Evidence) error { return nil })
		if err != nil || report.Accepted != 1 || report.BalanceChecks[0].Status != "missing" || report.StatementSources[0].Issue == "" || strings.Contains(report.StatementSources[0].ID, "sensitive") {
			t.Fatal(report, err)
		}
	}
}

func TestCAMTContinuityBookingBeforePeriod(t *testing.T) {
	const header = `<Document xmlns="` + camtNamespace + `"><BkToCstmrStmt><Stmt>
		<Id>current</Id><ElctrncSeqNb>2</ElctrncSeqNb>`
	const period = `<FrToDt><FrDtTm>2026-01-02T00:00:00Z</FrDtTm><ToDtTm>2026-01-03T00:00:00Z</ToDtTm></FrToDt>`
	const body = `<Acct><Id><IBAN>acct</IBAN></Id></Acct>
		<Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">10.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-01-02</Dt></Dt></Bal>
		<Bal><Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp><Amt Ccy="EUR">11.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Dt><Dt>2026-01-03</Dt></Dt></Bal>
		<Ntry><Amt Ccy="EUR">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts>
		<BookgDt><Dt>2026-02-01</Dt></BookgDt></Ntry>`
	const footer = `</Stmt></BkToCstmrStmt></Document>`
	previous := Statement{AccountID: 1, ImportID: 1,
		Balance: StatementBalance{Statement: 1, Status: "verified", Currency: "EUR", Closing: "1000"},
		Source: StatementSource{Statement: 1, ID: "previous", Electronic: "1",
			From: "2026-01-01T00:00:00Z", To: "2026-01-02T00:00:00Z", OpeningDate: "2026-01-01", ClosingDate: "2026-01-02"}}
	for _, tc := range []struct{ name, content, want string }{
		{"in period", period + strings.Replace(body, "2026-02-01", "2026-01-02", 1), "verified"},
		{"outside period", period + body, "indeterminate"},
		{"outside period before FrToDt", body + period, "indeterminate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report, err := Parse(strings.NewReader(header+tc.content+footer), Profile{Format: "camt053", AccountRef: "acct"}, 10, func(domain.Evidence) error { return nil })
			if err != nil || report.Accepted != 1 || report.BalanceChecks[0].Status != "verified" || report.BalanceChecks[0].Difference != "0" {
				t.Fatalf("expected an accepted entry and balanced statement: %+v, %v", report, err)
			}
			current := Statement{AccountID: 1, ImportID: 2, Balance: report.BalanceChecks[0], Source: report.StatementSources[0]}
			got := CheckContinuity([]Statement{previous, current})[1]
			if got.Current.Source.ID != "current" || got.Status != tc.want || (tc.want == "indeterminate" && (got.Difference != "" || got.Reason == "")) {
				t.Fatalf("want %s, got %+v", tc.want, got)
			}
		})
	}
}
