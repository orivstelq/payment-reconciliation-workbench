package storage

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/orivstelq/payment-reconciliation-workbench/internal/domain"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/ingestion"
	"github.com/orivstelq/payment-reconciliation-workbench/internal/money"
)

type Configuration struct {
	CheckerID      int64
	Label          string
	Kind           string
	SourceRef      string
	Currency       string
	EntityID       int64
	AccountID      int64
	LeftID         int64
	RightID        int64
	RelationshipID int64
	Rule           *domain.Rule
	Category       string
	Effective      time.Time
	Fee            *money.Fee
	Profile        *ingestion.Profile
}

func Configure(ctx context.Context, tx pgx.Tx, actor int64, kind string, in Configuration) (int64, error) {
	label := strings.TrimSpace(in.Label)
	if len(label) > 100 || len(in.SourceRef) > 128 || (in.SourceRef != "" && ingestion.Ref(in.SourceRef) == "") {
		return 0, domain.ErrInvalid
	}
	var id int64
	var err error
	switch kind {
	case "approval-policies":
		if in.CheckerID < 0 {
			return 0, domain.ErrInvalid
		}
		var allowed bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM app_user WHERE id=$1 AND active AND role='administrator')
 AND ($2::bigint=0 OR EXISTS(SELECT 1 FROM app_user WHERE id=$2 AND active AND role='approver'))`, actor, in.CheckerID).Scan(&allowed); err != nil {
			return 0, err
		}
		if !allowed {
			return 0, domain.ErrForbidden
		}
		seq, err := Append(ctx, tx, actor, "configuration.approval_policy", map[string]any{"kind": in.Kind, "checker": in.CheckerID})
		if err != nil {
			return 0, err
		}
		err = tx.QueryRow(ctx, `INSERT INTO approval_policy(kind,checker,audit_seq) VALUES($1,NULLIF($2,0),$3) RETURNING id`, in.Kind, in.CheckerID, seq).Scan(&id)
		return id, err
	case "entities":
		if label == "" {
			return 0, domain.ErrInvalid
		}
		err = tx.QueryRow(ctx, `INSERT INTO entity(label) VALUES($1) RETURNING id`, label).Scan(&id)
	case "accounts":
		if label == "" || (in.Kind != "bank" && in.Kind != "processor" && in.Kind != "ledger") {
			return 0, domain.ErrInvalid
		}
		err = tx.QueryRow(ctx, `INSERT INTO account(entity_id,kind,label,source_ref) VALUES($1,$2,$3,$4) RETURNING id`, in.EntityID, in.Kind, label, in.SourceRef).Scan(&id)
	case "relationships":
		if _, ok := money.Exponent(in.Currency); !ok || label == "" {
			return 0, domain.ErrInvalid
		}
		err = tx.QueryRow(ctx, `INSERT INTO relationship(entity_id,label,kind,currency,left_id,right_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			in.EntityID, label, in.Kind, in.Currency, in.LeftID, in.RightID).Scan(&id)
		if err == nil {
			_, err = tx.Exec(ctx, `INSERT INTO rule(relationship_id,window_days,max_pool,max_subset,budget) VALUES($1,5,60,8,40000)`, id)
		}
	case "rules":
		if in.Rule == nil || !in.Rule.Valid() {
			return 0, domain.ErrInvalid
		}
		rule := in.Rule
		err = tx.QueryRow(ctx, `INSERT INTO rule(relationship_id,window_days,max_pool,max_subset,budget,business_days,holidays,exact_only)
 VALUES($1,$2,$3,$4,$5,$6,coalesce($7::text[],'{}'),$8) RETURNING id`,
			in.RelationshipID, rule.WindowDays, rule.MaxPool, rule.MaxSubset, rule.Budget, rule.BusinessDays, rule.Holidays, rule.ExactOnly).Scan(&id)
	case "fee-schedules":
		if in.Fee == nil || in.Fee.Validate() != nil || in.Effective.IsZero() || !feeCategory(in.Category) ||
			(in.Category == "dispute_fee" && in.Fee.Numerator != 0) {
			return 0, domain.ErrInvalid
		}
		if _, ok := money.Exponent(in.Currency); !ok {
			return 0, domain.ErrInvalid
		}
		seq, err := Append(ctx, tx, actor, "configuration.fee_schedule_created", map[string]any{"account": in.AccountID, "currency": in.Currency, "category": in.Category, "terms": in.Fee, "effective": in.Effective})
		if err != nil {
			return 0, err
		}
		err = tx.QueryRow(ctx, `INSERT INTO fee_schedule(account_id,currency,category,effective_from,terms,audit_seq)
   SELECT id,$2,$3,$4,$5,$6 FROM account WHERE id=$1 AND kind='processor' RETURNING id`,
			in.AccountID, in.Currency, in.Category, in.Effective, in.Fee, seq).Scan(&id)
		return id, err
	case "mapping-profiles":
		if label == "" || in.Profile == nil || ingestion.AccountType(in.Profile.Format) == "" {
			return 0, domain.ErrInvalid
		}
		err = tx.QueryRow(ctx, `INSERT INTO mapping_profile(account_id,label,options)
   SELECT id,$2,$3 FROM account WHERE id=$1 AND kind=$4
   ON CONFLICT(account_id,label) DO UPDATE SET options=excluded.options RETURNING id`, in.AccountID, label, in.Profile, ingestion.AccountType(in.Profile.Format)).Scan(&id)
	default:
		return 0, domain.ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	payload := map[string]any{"id": id, "configuration": kind, "entity": in.EntityID, "currency": in.Currency, "left": in.LeftID, "right": in.RightID, "relationship": in.RelationshipID, "rule": in.Rule}
	_, err = Append(ctx, tx, actor, "configuration.changed", payload)
	return id, err
}

type ListOptions struct {
	From, To                     *time.Time
	After, Account, Relationship int64
	Query, Status, Currency      string
	Limit                        int
}

var views = map[string]string{
	"approval-policies": `SELECT p.*,coalesce(u.username,'Any independent approver') checker_name,
 CASE WHEN p.id=max(p.id) OVER(PARTITION BY p.kind) THEN 'current' ELSE 'superseded' END status
 FROM approval_policy p LEFT JOIN app_user u ON u.id=p.checker`,
	"entities":         `SELECT id,label FROM entity`,
	"accounts":         `SELECT a.id,a.label,a.kind,a.entity_id,e.label entity FROM account a JOIN entity e ON e.id=a.entity_id`,
	"relationships":    `SELECT r.*,l.label left_account,b.label right_account FROM relationship r JOIN account l ON l.id=r.left_id JOIN account b ON b.id=r.right_id`,
	"rules":            `SELECT v.*,r.label relationship FROM rule v JOIN relationship r ON r.id=v.relationship_id`,
	"fee-schedules":    `SELECT f.*,a.label account FROM fee_schedule f JOIN account a ON a.id=f.account_id`,
	"mapping-profiles": `SELECT m.*,a.label account FROM mapping_profile m JOIN account a ON a.id=m.account_id`,
	"imports": `SELECT i.id,i.account_id,a.label account,i.format,i.digest,i.created_at,i.result,
  (SELECT coalesce(jsonb_agg(jsonb_build_object('Status',c.result->>'Status','From',c.date_from,'To',c.date_to,'SummarySHA256',c.summary_digest) ORDER BY c.id),'[]') FROM stripe_report_control c WHERE c.import_id=i.id) report_controls FROM import_batch i JOIN account a ON a.id=i.account_id`,
	"events": `SELECT e.id,e.account_id,a.label account,e.currency,e.category,e.reference,e.related,e.payout,e.source_id,e.effective,e.ingested,
   e.net::text units,e.quarantined,e.import_id,e.row_number,e.audit_seq,e.body FROM evidence e JOIN account a ON a.id=e.account_id`,
	"settlements": `SELECT e.id,e.account_id,a.label account,e.payout,e.currency,e.reference,e.effective,e.net::text units,e.quarantined,
  (SELECT count(*) FROM evidence i WHERE i.account_id=e.account_id AND i.payout=e.payout AND i.currency=e.currency AND i.category NOT LIKE 'payout_%') item_count,
  (SELECT sum(i.net)::text FROM evidence i WHERE i.account_id=e.account_id AND i.payout=e.payout AND i.currency=e.currency AND i.category NOT LIKE 'payout_%' AND NOT i.quarantined) item_total
  FROM evidence e JOIN account a ON a.id=e.account_id WHERE e.category='payout_initiated'`,
	"runs": `SELECT j.id,j.relationship_id,r.currency,r.label relationship,j.rule_id,j.state status,j.attempt,j.progress,j.created_at,j.lease_until,j.error,j.cutoff,j.date_from,j.date_to,j.result FROM job j JOIN relationship r ON r.id=j.relationship_id`,
	"matches": `SELECT g.id,g.relationship_id,r.label relationship,r.currency,g.job_id,g.audit_seq,g.trace,
  CASE WHEN mr.match_id IS NULL THEN 'active' ELSE 'reversed' END status
  FROM match_group g JOIN relationship r ON r.id=g.relationship_id LEFT JOIN match_reversal mr ON mr.match_id=g.id`,
	"exceptions": `SELECT x.id,x.relationship_id,x.evidence_id,x.import_id,x.kind,x.severity,x.status,x.owner_id,u.username owner,
  e.currency,CASE WHEN x.kind='fee_variance' THEN ((x.detail->>'LeftAmount')::numeric-(x.detail->>'RightAmount')::numeric)::text ELSE e.net::text END units,e.source_id,e.category,x.detail,x.created_at,x.updated_at
  FROM exception x LEFT JOIN evidence e ON e.id=x.evidence_id LEFT JOIN app_user u ON u.id=x.owner_id`,
	"approvals": `SELECT p.id,p.kind,p.maker,u.username maker_name,p.exception_id,p.relationship_id,p.rationale,p.details,p.audit_seq,a.checker,(SELECT username FROM app_user WHERE id=a.checker) checker_name,
 (SELECT checker FROM approval_policy WHERE kind=p.kind ORDER BY id DESC LIMIT 1) required_checker,
  a.rationale decision_rationale,CASE WHEN a.proposal_id IS NULL THEN 'pending' WHEN a.approved THEN 'approved' ELSE 'rejected' END status
  FROM proposal p JOIN app_user u ON u.id=p.maker LEFT JOIN approval a ON a.proposal_id=p.id`,
	"journal": `SELECT id,proposal_id,audit_seq,currency,debit,credit,units::text,reversal_of FROM journal`,
	"periods": `SELECT p.id,p.relationship_id,r.label relationship,p.date_from,p.date_to,p.state status,
  (SELECT max(s.id) FROM close_snapshot s WHERE s.period_id=p.id) snapshot_id FROM close_period p JOIN relationship r ON r.id=p.relationship_id`,
	"audit": `SELECT a.seq id,a.occurred_at,a.actor,u.username,a.action,encode(a.hash,'hex') hash,
  convert_from(a.payload,'UTF8')::jsonb payload FROM audit_event a LEFT JOIN app_user u ON u.id=a.actor`,
	"users": `SELECT id,username,role,active,created_at FROM app_user`,
}

// Only known view columns may enter predicates. A filter on an absent
// column used to compare JSON null and must still return no rows.
var listColumns = map[string][]string{
	"approval-policies": {"status"},
	"relationships":     {"currency"},
	"rules":             {"relationship_id"},
	"fee-schedules":     {"account_id", "currency"},
	"mapping-profiles":  {"account_id"},
	"imports":           {"account_id"},
	"events":            {"account_id", "currency", "effective"},
	"settlements":       {"account_id", "currency", "effective"},
	"runs":              {"status", "currency", "relationship_id", "date_from"},
	"matches":           {"status", "currency", "relationship_id"},
	"exceptions":        {"status", "currency", "relationship_id"},
	"approvals":         {"status", "relationship_id"},
	"journal":           {"currency"},
	"periods":           {"status", "relationship_id", "date_from"},
}

func listSQL(resource string, opt ListOptions) (string, []any) {
	cols := listColumns[resource]
	var args []any
	bind := func(value any) string { args = append(args, value); return "$" + strconv.Itoa(len(args)) }
	where := " WHERE true"
	filter := func(column, op string, value any) {
		if !slices.Contains(cols, column) {
			where += " AND false"
			return
		}
		where += " AND v." + column + op + bind(value)
	}
	if opt.After != 0 {
		where += " AND v.id<" + bind(opt.After)
	}
	if opt.Status != "" {
		filter("status", "=", opt.Status)
	}
	if opt.Currency != "" {
		filter("currency", "=", opt.Currency)
	}
	if opt.Account != 0 {
		filter("account_id", "=", opt.Account)
	}
	if opt.Relationship != 0 {
		filter("relationship_id", "=", opt.Relationship)
	}
	date := "effective"
	if slices.Contains(cols, "date_from") {
		date = "date_from"
	}
	if opt.From != nil {
		filter(date, ">=", *opt.From)
	}
	if opt.To != nil {
		filter(date, "<", *opt.To)
	}
	// Preserve the original searchable keys and nested values. New display labels
	// must not broaden saved searches for configurations.
	if opt.Query != "" {
		document := "to_jsonb(v)"
		switch resource {
		case "rules":
			document = "(to_jsonb(v)-'relationship')"
		case "fee-schedules", "mapping-profiles":
			document = "(to_jsonb(v)-'account')"
		}
		where += " AND " + document + "::text ILIKE '%' || " + bind(opt.Query) + "::text || '%'"
	}
	query := "SELECT to_jsonb(v) FROM (" + views[resource] + ") v" + where + " ORDER BY v.id DESC LIMIT " + bind(opt.Limit)
	return query, args
}

func (s *Store) List(ctx context.Context, resource string, opt ListOptions) ([]json.RawMessage, error) {
	if _, ok := views[resource]; !ok {
		return nil, domain.ErrNotFound
	}
	query, args := listSQL(resource, opt)
	return JSONRows(ctx, s.DB, query, args...)
}

func (s *Store) Detail(ctx context.Context, resource string, id int64) (json.RawMessage, error) {
	view, ok := views[resource]
	if !ok {
		return nil, domain.ErrNotFound
	}
	extra := "'{}'::jsonb"
	switch resource {
	case "approvals":
		extra = `jsonb_build_object('proposed_legs',(SELECT jsonb_agg(q) FROM (
 SELECT e.id,e.currency,e.source_id,e.reference,l."Side" side,l."Units" units
 FROM jsonb_to_recordset(coalesce(nullif(v.details->'Legs','null'),'[]')) l("EvidenceID" bigint,"Side" text,"Units" text)
 JOIN evidence e ON e.id=l."EvidenceID" ORDER BY l."Side",e.id) q),
 'source',(SELECT jsonb_build_object('source_id',e.source_id,'batch',e.import_id,'reference',e.reference,'units',e.net::text,'currency',e.currency)
 FROM exception x JOIN evidence e ON e.id=x.evidence_id WHERE x.id=v.exception_id),
 'revision',(SELECT to_jsonb(b) FROM bank_revision b WHERE b.exception_id=v.exception_id))`
	case "events":
		extra = `jsonb_build_object('revision',(SELECT to_jsonb(c) FROM reference_correction c WHERE c.evidence_id=v.id),
 'capacity',(SELECT jsonb_agg(c) FROM (
 SELECT r.id,r.label, coalesce(a.used,0)::text allocated,
 CASE WHEN v.quarantined THEN NULL ELSE coalesce(u.units,0)::text END remaining
 FROM relationship r LEFT JOIN LATERAL (SELECT sum(l.units) used FROM allocation l JOIN relationship m ON m.id=l.relationship_id
 WHERE m.kind=r.kind AND l.evidence_id=v.id AND NOT EXISTS(SELECT 1 FROM match_reversal rev WHERE rev.match_id=l.match_id)) a ON true
 LEFT JOIN LATERAL (SELECT units FROM close_unallocated(r.id,v.effective,v.effective+interval '1 microsecond') WHERE evidence_id=v.id) u ON true
 WHERE v.account_id IN (r.left_id,r.right_id) AND r.currency=v.currency AND (a.used IS NOT NULL OR u.units IS NOT NULL)
 ORDER BY r.id) c),
 'history',(SELECT jsonb_agg(h) FROM (SELECT m.id,m.audit_seq,a.side,a.units::text,rev.audit_seq reversed_at,m.trace->>'Pass' method
 FROM allocation a JOIN match_group m ON m.id=a.match_id LEFT JOIN match_reversal rev ON rev.match_id=m.id WHERE a.evidence_id=v.id ORDER BY m.id DESC LIMIT 100) h),
 'related_events',(SELECT coalesce(jsonb_agg(x),'[]') FROM (
    SELECT e.id,e.category,e.source_id,e.reference,e.effective,e.net::text units
    FROM evidence e WHERE e.id<>v.id AND e.account_id=v.account_id AND e.currency=v.currency AND
    ((v.payout<>'' AND e.payout=v.payout AND (v.category LIKE 'payout_%' OR e.category LIKE 'payout_%')) OR (v.source_id<>'' AND e.related=v.source_id) OR (v.reference<>'' AND e.related=v.reference) OR
    (v.related<>'' AND (e.reference=v.related OR e.source_id=v.related)))
    ORDER BY e.effective,e.id LIMIT 100) x))`
	case "settlements":
		extra = `jsonb_build_object('items',(SELECT coalesce(jsonb_agg(x),'[]') FROM (
   SELECT id,category,source_id,gross::text,net::text,body->>'Fee' fee,quarantined FROM evidence i
   WHERE i.payout=v.payout AND i.account_id=v.account_id AND i.currency=v.currency AND i.id<>v.id
   ORDER BY i.effective,i.id LIMIT 250) x),
   'bank_allocations',(SELECT coalesce(jsonb_agg(x),'[]') FROM (
   SELECT e.id,e.reference,e.effective,b.units::text FROM allocation a JOIN match_group m ON m.id=a.match_id
   JOIN relationship r ON r.id=m.relationship_id JOIN allocation b ON a.match_id=b.match_id AND b.side='right'
   JOIN evidence e ON e.id=b.evidence_id WHERE r.kind='payout_bank' AND a.evidence_id=v.id AND NOT EXISTS(SELECT 1 FROM match_reversal mr WHERE mr.match_id=m.id)
   ORDER BY e.id LIMIT 100) x))`
	case "matches":
		extra = `jsonb_build_object('legs',(SELECT coalesce(jsonb_agg(x),'[]') FROM (
   SELECT l.evidence_id,l.side,l.units::text,e.source_id,e.reference,e.category,e.effective,a.label account
   FROM allocation l JOIN evidence e ON e.id=l.evidence_id JOIN account a ON a.id=e.account_id WHERE l.match_id=v.id ORDER BY l.side,l.evidence_id) x))`
	case "imports":
		extra = `jsonb_build_object('report_controls',(SELECT coalesce(jsonb_agg(c.result ORDER BY c.id),'[]') FROM stripe_report_control c WHERE c.import_id=v.id))`
	case "exceptions":
		extra = `jsonb_build_object('candidates',(SELECT jsonb_agg(q) FROM (SELECT e.id,e.reference,e.source_id,e.currency,e.net::text units FROM evidence e
 WHERE e.id IN (SELECT value::bigint FROM jsonb_array_elements_text(nullif(v.detail->'EvidenceIDs','null')))
 AND e.id<>v.evidence_id AND e.currency=v.currency ORDER BY e.id LIMIT 60) q),
 'notes',(SELECT coalesce(jsonb_agg(x),'[]') FROM (
   SELECT n.note,u.username actor,a.occurred_at FROM exception_note n JOIN audit_event a ON a.seq=n.audit_seq
   LEFT JOIN app_user u ON u.id=a.actor WHERE n.exception_id=v.id ORDER BY n.id DESC LIMIT 100) x),
   'evidence',(SELECT body FROM evidence WHERE id=v.evidence_id),
   'revision',(SELECT to_jsonb(b)||jsonb_build_object(
    'periods',(SELECT jsonb_agg(p.id) FROM close_period p JOIN relationship r ON r.id=p.relationship_id WHERE r.right_id=b.account_id AND r.currency=b.currency AND p.date_from<=b.effective AND p.date_to>b.effective),
    'runs',(SELECT jsonb_agg(j.id) FROM job j JOIN relationship r ON r.id=j.relationship_id WHERE r.right_id=b.account_id AND r.currency=b.currency AND j.date_from<=b.effective AND j.date_to>b.effective))
    FROM bank_revision b WHERE b.exception_id=v.id))`
	case "periods":
		extra = `jsonb_build_object('snapshots',(SELECT jsonb_agg(jsonb_build_object('id',id,'cutoff',cutoff,'sequence',audit_seq) ORDER BY id DESC) FROM close_snapshot WHERE period_id=v.id),
 'snapshot',(SELECT body FROM close_snapshot WHERE id=v.snapshot_id))`
	}
	var raw json.RawMessage
	err := s.DB.QueryRow(ctx, `SELECT to_jsonb(v)||`+extra+` FROM (`+view+`) v WHERE id=$1`, id).Scan(&raw)
	return raw, err
}
