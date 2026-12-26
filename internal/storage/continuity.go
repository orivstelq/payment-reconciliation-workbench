package storage

import (
	"context"
	"fmt"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/ingestion"
)

// StatementContinuity reads a single PostgreSQL snapshot of confirmed imports.
// Never infer adjacency on a truncated page of import history.
func (s *Store) StatementContinuity(ctx context.Context, account int64) ([]ingestion.Continuity, error) {
	return statementContinuity(ctx, s.DB, account)
}

func statementContinuity(ctx context.Context, q Queryer, account int64) ([]ingestion.Continuity, error) {
	const limit = 5000
	rows, err := q.Query(ctx, `SELECT i.id,i.digest,b.balance,
 coalesce((i.result#>'{Report,StatementSources}')->(b.ordinal-1)::int,'{}'::jsonb)
 FROM import_batch i JOIN account a ON a.id=i.account_id
 CROSS JOIN LATERAL jsonb_array_elements(i.result#>'{Report,BalanceChecks}') WITH ORDINALITY b(balance,ordinal)
 WHERE a.id=$1 AND a.kind='bank' AND a.source_ref<>'' AND i.format='camt053'
 LIMIT $2`, account, limit+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var statements []ingestion.Statement
	for rows.Next() {
		if len(statements) == limit {
			return nil, fmt.Errorf("%w: continuity review exceeds %d statements for this account", domain.ErrConflict, limit)
		}
		st := ingestion.Statement{AccountID: account}
		if err := rows.Scan(&st.ImportID, &st.Digest, &st.Balance, &st.Source); err != nil {
			return nil, err
		}
		statements = append(statements, st)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ingestion.CheckContinuity(statements), nil
}
