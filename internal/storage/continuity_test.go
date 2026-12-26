package storage

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/ingestion"
)

func TestPostgresStatementContinuity(t *testing.T) {
	s := openTest(t)
	ctx := t.Context()
	createFixture(t, s)
	executeSQL(t, s, `INSERT INTO account(entity_id,kind,label,source_ref) VALUES
 (1,'bank','Statement bank','fixture-bank'),(1,'bank','Other bank','other-bank')`)

	// Every statement is independently balanced with a one dollar credit.
	statement := func(id, seq string, day, opening int) string {
		return fmt.Sprintf(`<Stmt><Id>%s</Id><ElctrncSeqNb>%s</ElctrncSeqNb>
  <FrToDt><FrDtTm>2026-03-%02dT00:00:00Z</FrDtTm><ToDtTm>2026-03-%02dT00:00:00Z</ToDtTm></FrToDt>
  <Acct><Id><Othr><Id>fixture-bank</Id></Othr></Id><Ccy>USD</Ccy></Acct>
  <Bal><Tp><CdOrPrtry><Cd>OPBD</Cd></CdOrPrtry></Tp><Amt Ccy="USD">%d.00</Amt><CdtDbtInd>DBIT</CdtDbtInd><Dt><Dt>2026-03-%02d</Dt></Dt></Bal>
  <Bal><Tp><CdOrPrtry><Cd>CLBD</Cd></CdOrPrtry></Tp><Amt Ccy="USD">%d.00</Amt><CdtDbtInd>DBIT</CdtDbtInd><Dt><Dt>2026-03-%02d</Dt></Dt></Bal>
  <Ntry><Amt Ccy="USD">1.00</Amt><CdtDbtInd>CRDT</CdtDbtInd><Sts><Cd>BOOK</Cd></Sts>
  <BookgDt><Dt>2026-03-%02d</Dt></BookgDt><AcctSvcrRef>credit-%s</AcctSvcrRef></Ntry></Stmt>`,
			id, seq, day, day+1, opening, day, opening-1, day+1, day, id)
	}
	confirm := func(token, body string) ImportResult {
		t.Helper()
		xml := `<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.08"><BkToCstmrStmt>` + body + `</BkToCstmrStmt></Document>`
		var items []domain.Evidence
		report, err := ingestion.Parse(strings.NewReader(xml), ingestion.Profile{Format: "camt053", AccountRef: "fixture-bank"}, 10, func(item domain.Evidence) error { items = append(items, item); return nil })
		if err != nil {
			t.Fatal(err)
		}
		for _, b := range report.BalanceChecks {
			if b.Status != "verified" {
				t.Fatal(b)
			}
		}
		if token == "legacy" {
			report.StatementSources = nil
		}
		if err := s.Stage(ctx, token, 1, 3, "camt053", report, items); err != nil {
			t.Fatal(err)
		}
		var result ImportResult
		if err := s.Write(ctx, func(tx pgx.Tx) error {
			var err error
			result, err = Confirm(ctx, tx, 1, token)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return result
	}
	read := func() []ingestion.Continuity {
		t.Helper()
		result, err := s.StatementContinuity(ctx, 3)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	second := statement("B", "002", 2, 9)
	later := confirm("later", statement("C", "3", 3, 11)+second)
	if duplicate := confirm("again", statement("C", "3", 3, 11)+second); !duplicate.Duplicate || duplicate.ID != later.ID {
		t.Fatal(duplicate)
	}
	if got := read(); len(got) != 2 || got[0].Status != "indeterminate" || got[1].Status != "mismatch" || got[1].Difference != "-300" {
		t.Fatal(got)
	}
	first := confirm("first", statement("A", "1", 1, 10))
	confirm("unknown", strings.Replace(statement("D", "4", 4, 10), "<ElctrncSeqNb>4</ElctrncSeqNb>", "", 1))
	confirm("legacy", statement("E", "5", 5, 9))

	state := func() string {
		t.Helper()
		var counts string
		if err := s.DB.QueryRow(ctx, `SELECT json_build_array((SELECT count(*) FROM audit_event),
   (SELECT count(*) FROM import_batch),(SELECT count(*) FROM evidence),(SELECT count(*) FROM exception),
   (SELECT count(*) FROM allocation),(SELECT count(*) FROM approval),(SELECT count(*) FROM journal),
   (SELECT count(*) FROM close_snapshot))::text`).Scan(&counts); err != nil {
			t.Fatal(err)
		}
		return counts
	}
	before := state()
	got := read()
	if len(got) != 5 || !reflect.DeepEqual(got, read()) || before != state() {
		t.Fatal(got)
	}
	for _, item := range got {
		switch item.Current.Source.ID {
		case "B":
			if item.Status != "verified" || item.Difference != "0" || item.Previous == nil || item.Previous.ImportID != first.ID || item.Current.ImportID != later.ID || item.Current.Balance.Statement != 2 || item.Current.Source.Electronic != "002" || item.Current.Digest != later.Report.Digest {
				t.Fatal(item)
			}
		case "C":
			if item.Status != "mismatch" || item.Difference != "-300" {
				t.Fatal(item)
			}
		default:
			if item.Status != "indeterminate" || item.Difference != "" {
				t.Fatal(item)
			}
		}
	}
	if other, err := s.StatementContinuity(ctx, 4); err != nil || len(other) != 0 {
		t.Fatal(other, err)
	}
	executeSQL(t, s, `INSERT INTO relationship(entity_id,label,kind,currency,left_id,right_id) VALUES(1,'Statements','payout_bank','USD',1,3);
 INSERT INTO close_period(relationship_id,date_from,date_to) VALUES(2,'2026-03-01','2026-04-01')`)
	check, _, err := CheckPeriod(ctx, s.DB, 1)
	if err != nil || !strings.Contains(strings.Join(check.Blockers, " "), "Opening booked balance differs") {
		t.Fatal(check, err)
	}
	// A distinct re-export still contributes ambiguous statement evidence,
	// even when the existing row identity prevents another financial entry.
	if duplicate := confirm("overlap", second); duplicate.ExactDuplicates != 1 || duplicate.Accepted != 0 {
		t.Fatal(duplicate)
	}
	for _, item := range read() {
		if item.Status != "indeterminate" || item.Difference != "" {
			t.Fatal(item)
		}
	}
}
