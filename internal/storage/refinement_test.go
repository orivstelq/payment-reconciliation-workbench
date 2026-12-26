package storage

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
)

func TestPostgresFilteredPages(t *testing.T) {
	s := openTest(t)
	rel, left, right := createFixture(t, s)
	from := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	to := from.Add(time.Hour)
	check := func(resource string, opt ListOptions, want ...int64) {
		t.Helper()
		got, err := s.List(t.Context(), resource, opt)
		if err != nil || len(got) != len(want) {
			t.Fatalf("%s %+v: %d rows %v", resource, opt, len(got), err)
		}
		for i, raw := range got {
			var row struct{ ID int64 }
			if json.Unmarshal(raw, &row) != nil || row.ID != want[i] {
				t.Fatal(resource, i, row)
			}
		}
	}
	for name := range views {
		if _, err := s.List(t.Context(), name, ListOptions{Limit: 2}); err != nil {
			t.Fatal(name, err)
		}
	}
	opt := ListOptions{Limit: 1, Query: "FiXtUrE_A", Currency: "USD", From: &from, To: &to}
	check("events", opt, right)
	opt.After = right
	check("events", opt, left)
	opt.After = left
	check("events", opt)
	check("events", ListOptions{Account: 2, Limit: 5}, right)
	check("events", ListOptions{To: &from, Limit: 5})
	check("events", ListOptions{Currency: "JPY", Limit: 5})
	check("events", ListOptions{Status: "open", Limit: 5})
	check("events", ListOptions{Query: "' OR true --", Limit: 5})
	check("settlements", ListOptions{Account: 1, Limit: 5, From: &from, To: &to}, left)
	check("rules", ListOptions{Relationship: rel.ID, Limit: 5}, 1)
	check("rules", ListOptions{Relationship: rel.ID + 1, Limit: 5})
	executeSQL(t, s, "INSERT INTO close_period(relationship_id,date_from,date_to) VALUES(1,$1,$2)", from, to)
	check("periods", ListOptions{Status: "open", Relationship: 1, Limit: 2}, 1)
	check("periods", ListOptions{Status: "closed", Limit: 2})
}

func TestPostgresConcurrentReadiness(t *testing.T) {
	s := openTest(t)
	createFixture(t, s)
	executeSQL(t, s, "INSERT INTO close_period(relationship_id,date_from,date_to) VALUES(1,'2026-01-01','2026-02-01')")
	ctx := t.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	// Stall the second query after the reader has observed the open period.
	if _, err := tx.Exec(ctx, "LOCK TABLE exception IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
	type result struct {
		check PeriodCheck
		err   error
	}
	done := make(chan result, 1)
	go func() { c, e := s.PeriodReadiness(ctx, 1); done <- result{c, e} }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		var blocked bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM pg_locks WHERE relation='exception'::regclass AND NOT granted)").Scan(&blocked); err != nil {
			t.Fatal(err)
		}
		if blocked {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("reader never reached scope query")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO exception(scope_key,relationship_id,evidence_id,kind,severity,detail) VALUES('new',1,1,'missing_in_bank','warning','{}')`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil || got.check.Exceptions != 0 || got.check.Evidence != 2 {
		t.Fatal(got)
	}
	next, err := s.PeriodReadiness(ctx, 1)
	if err != nil || next.Exceptions != 1 {
		t.Fatal(next, err)
	}
}

func TestPostgresJournalCommitRejectsInvalidAmounts(t *testing.T) {
	s := openTest(t)
	createFixture(t, s)
	executeSQL(t, s, `INSERT INTO exception(scope_key,relationship_id,evidence_id,kind,severity,detail,status) VALUES('a',1,1,'missing_in_bank','warning','{}','pending_approval')`)
	for i, amount := range []string{"1.001", "1.00"} {
		bad := proposalRecord{ProposalInput: ProposalInput{Kind: "journal", ExceptionID: 1, RelationshipID: 1, Currency: "USD", Amount: amount, Debit: "cash", Credit: "variance"}, JournalUnits: 101, FindingDigest: "44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a"}
		executeSQL(t, s, `INSERT INTO proposal(kind,exception_id,relationship_id,maker,audit_seq,rationale,details) VALUES('journal',1,1,1,1,'synthetic',$1)`, bad)
		if err := decideForTest(t, s, int64(i+1), true); !errors.Is(err, domain.ErrInvalid) {
			t.Fatal(err)
		}
	}
	var n int
	if err := s.DB.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM journal)+(SELECT count(*) FROM approval)").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}
