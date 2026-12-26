package storage

import (
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
	"net/url"
	"os"
	"os/exec"
	"testing"
	"time"
)

// Opt in on an isolated database. The child owns only a leased job in
// the test schema. Stop it while it waits for the financial writer lock.
func TestPostgresWorkerTermination(t *testing.T) {
	if os.Getenv("WORKBENCH_RECOVERY_TEST") != "1" {
		t.Skip("set WORKBENCH_RECOVERY_TEST=1")
	}
	ctx := t.Context()
	if schema := os.Getenv("WORKBENCH_CHILD_SCHEMA"); schema != "" {
		u, err := url.Parse(os.Getenv("WORKBENCH_TEST_DATABASE"))
		if err != nil {
			t.Fatal("test database URL")
		}
		values := u.Query()
		values.Set("search_path", schema)
		u.RawQuery = values.Encode()
		s, err := Open(ctx, u.String())
		if err != nil {
			t.Fatal("child connection")
		}
		defer s.DB.Close()
		job, err := s.Claim(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.execute(ctx, job); err != nil {
			t.Fatal(err)
		}
		return
	}
	s := openTest(t)
	rel, _, _ := createFixture(t, s)
	var schema string
	if err := s.DB.QueryRow(ctx, "SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	queue := func() int64 {
		var id int64
		if err := s.Write(ctx, func(tx pgx.Tx) error {
			var e error
			id, e = Queue(ctx, tx, 1, RunInput{RelationshipID: rel.ID, From: start, To: start.AddDate(0, 1, 0)})
			return e
		}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := queue()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(842676,1)"); err != nil {
		t.Fatal(err)
	}
	child := func() *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPostgresWorkerTermination$")
		cmd.Env = append(os.Environ(), "WORKBENCH_CHILD_SCHEMA="+schema)
		return cmd
	}
	cmd := child()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	for deadline := time.Now().Add(12 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		var ready bool
		if err := s.DB.QueryRow(ctx, `SELECT attempt=1 AND state='running' AND EXISTS(SELECT 1 FROM pg_locks WHERE locktype='advisory' AND classid=842676 AND objid=1 AND NOT granted) FROM job WHERE id=$1`, id).Scan(&ready); err != nil {
			t.Fatal(err)
		}
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("worker did not reach commit")
		}
	}
	started := time.Now()
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("worker was not killed")
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Claim(ctx); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("lease stolen", err)
	}
	for {
		var expired bool
		if err := s.DB.QueryRow(ctx, "SELECT lease_until<=clock_timestamp() FROM job WHERE id=$1", id).Scan(&expired); err != nil {
			t.Fatal(err)
		}
		if expired {
			break
		}
		if time.Since(started) > 30*time.Second {
			t.Fatal("lease did not expire")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if out, err := child().CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	var valid bool
	if err := s.DB.QueryRow(ctx, `SELECT attempt=2 AND state='succeeded' AND (SELECT count(*) FROM match_group)=1
 AND (SELECT count(*) FROM audit_event WHERE action='run.completed')=1 AND (SELECT count(*) FROM allocation)=2 FROM job WHERE id=$1`, id).Scan(&valid); err != nil || !valid {
		t.Fatal(err, valid)
	}
	t.Log("termination through recovery", time.Since(started))
	id = queue()
	job, err := s.Claim(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Write(ctx, func(tx pgx.Tx) error { return CancelJob(ctx, tx, 1, id) }); err != nil {
		t.Fatal(err)
	}
	if err := s.execute(ctx, job); !errors.Is(err, domain.ErrLease) {
		t.Fatal("cancelled worker could commit", err)
	}
}
