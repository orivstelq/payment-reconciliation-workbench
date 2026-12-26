package storage

import (
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
	"testing"
	"time"
)

func TestReviewedReferenceAtCutoff(t *testing.T) {
	s := openTest(t)
	ctx := t.Context()
	rel, _, _ := createFixture(t, s)
	executeSQL(t, s, `INSERT INTO app_user(username,password_hash,role) VALUES('other','unused-test-hash','approver'),('admin','unused-test-hash','administrator')`)
	entry := domain.Evidence{SourceID: "deposit", Currency: "USD", Net: 321, Category: "bank_credit", Reference: "typo", Effective: time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)}
	confirmFixture(t, s, 2, 1, "bank_csv", []domain.Evidence{entry}, nil)
	before, err := Head(ctx, s.DB)
	if err != nil {
		t.Fatal(err)
	}
	entry.Reference = "corrected"
	confirmFixture(t, s, 2, 2, "bank_csv", []domain.Evidence{entry}, nil)
	var exception, original int64
	if err := s.DB.QueryRow(ctx, "SELECT exception_id,original_id FROM bank_revision").Scan(&exception, &original); err != nil {
		t.Fatal(err)
	}
	proposal, err := proposeForTest(t, s, ProposalInput{Kind: "bank_reference", OriginalID: original, ExceptionID: exception})
	if err != nil {
		t.Fatal(err)
	}
	policy := func(who int64) error {
		return s.Write(ctx, func(tx pgx.Tx) error {
			_, err := Configure(ctx, tx, 4, "approval-policies", Configuration{Kind: "bank_reference", CheckerID: who})
			return err
		})
	}
	if _, err := s.Simulate(ctx, RunInput{RelationshipID: rel.ID, From: entry.Effective, To: entry.Effective.Add(time.Hour)}); !errors.Is(err, domain.ErrConflict) {
		t.Fatal("unchecked conflict", err)
	}
	if err := policy(3); err != nil {
		t.Fatal(err)
	}
	if err := decideForTest(t, s, proposal, true); !errors.Is(err, domain.ErrForbidden) {
		t.Fatal(err)
	}
	if err := policy(2); err != nil {
		t.Fatal(err)
	}
	prior, err := Head(ctx, s.DB)
	if err != nil {
		t.Fatal(err)
	}
	if err := decideForTest(t, s, proposal, true); err != nil {
		t.Fatal(err)
	}
	requireFindingStatus(t, s, exception, "resolved")
	for cutoff, want := range map[int64]string{before.Sequence: "typo", prior.Sequence + 1: "corrected"} {
		items, err := snapshot(ctx, s.DB, RunInput{Cutoff: cutoff, From: entry.Effective, To: entry.Effective.Add(time.Hour)}, rel, domain.Rule{WindowDays: 5})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, item := range items {
			if item.Evidence.ID == original {
				found = item.Evidence.Reference == want && item.Remaining == 321
			}
		}
		if !found {
			t.Fatal(cutoff, items)
		}
	}
	entry.Net = 300
	confirmFixture(t, s, 2, 3, "bank_csv", []domain.Evidence{entry}, nil)
	var n int
	if err := s.DB.QueryRow(ctx, "SELECT count(*) FROM bank_revision").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
