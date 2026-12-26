import { useState } from 'react';
import { keepPreviousData, useInfiniteQuery, useQuery } from '@tanstack/react-query';
import { api, date, get, label, type Row } from './api';
import { amount, decimal, parseUnits } from './money';
import { Busy, ErrorLine, Field, Form } from './ui';

type Choice = {
  id: number; account: string; source_id: string; reference: string;
  currency: string; effective: string; side: 'left' | 'right'; remaining: string;
};
type Page = { Items: Choice[]; More: boolean };
type Draft = { key: number; evidence?: Choice; value: string };

export function Assignee({ owner }: { owner: unknown }) {
  const users = useQuery({ queryKey: ['assignees'], queryFn: () => api<Row[]>('assignees') });
  return <>
    <label className="field"><span>Assignee</span>
      <select name="OwnerID" defaultValue="">
        <option value="">Keep {owner ? String(owner) : 'unassigned'}</option>
        <option value="0">Unassign</option>
        {users.data?.map(user => <option value={user.id} key={user.id}>{String(user.username)}</option>)}
      </select>
    </label>
    <ErrorLine error={users.error} />
  </>;
}

function describe(item: Choice) {
  return [label(item.side), item.source_id || '#' + item.id, item.account, item.reference].filter(Boolean).join(' · ');
}

function preview(drafts: Draft[], currency: string) {
  const totals = { left: 0n, right: 0n };
  const seen = new Set<number>();
  const sides = new Set<string>();
  const legs = [];
  const errors: string[] = [];
  for (const [index, draft] of drafts.entries()) {
    try {
      const item = draft.evidence;
      if (!item) throw new Error('Select evidence.');
      if (item.currency !== currency || seen.has(item.id)) throw new Error('Select distinct evidence in ' + currency + '.');
      seen.add(item.id);
      const units = parseUnits(draft.value, currency);
      const capacity = BigInt(item.remaining);
      if (units === 0n || (units < 0n) !== (capacity < 0n)) throw new Error('Use the same sign as the available balance and a nonzero amount.');
      if (capacity > 0n ? units > capacity : units < capacity) throw new Error('Amount exceeds remaining capacity.');
      totals[item.side] += units;
      sides.add(item.side);
      legs.push({ EvidenceID: item.id, Side: item.side, Units: units.toString() });
    } catch (error) {
      errors.push('Leg ' + (index + 1) + ' · ' + (error as Error).message);
    }
  }
  if (!errors.length && sides.size < 2) errors.push('Include both left and right evidence.');
  if (!errors.length && totals.left !== totals.right) errors.push('The signed totals must agree.');
  return { ...totals, legs, errors };
}

export function AllocationForm({ row, submit }: { row: Row; submit: (input: object) => Promise<void> }) {
  const [query, setQuery] = useState('');
  const [drafts, setDrafts] = useState<Draft[]>([{ key: 1, value: '' }, { key: 2, value: '' }]);
  const [nextKey, setNextKey] = useState(3);
  const currency = String(row.currency);
  const options = useInfiniteQuery({
    queryKey: ['allocation-options', row.id, query], initialPageParam: 0, placeholderData: keepPreviousData,
    queryFn: ({pageParam}) => api<Page>('exceptions/' + row.id + '/allocation-options?q=' +
      encodeURIComponent(query) + (pageParam ? '&after=' + pageParam : '')),
    getNextPageParam: page => page.More ? page.Items.at(-1)?.id : undefined,
  });
  const choices = options.data?.pages.flatMap(page => page.Items) ?? [];
  const source = choices.find(item => item.id === row.evidence_id);
  if (options.isPending && !query) return <Busy />;
  if (options.error) return <ErrorLine error={options.error} />;
  if (!source && !options.isPending) return <p role="status">This finding has no eligible remaining allocation. Refresh the investigation before proposing a match.</p>;
  const entries = drafts.map(draft => draft.key === 1 && source ?
    { ...draft, evidence: source, value: draft.evidence ? draft.value : decimal(BigInt(source.remaining), currency) } : draft);
  const result = preview(entries, currency);
  const update = (key: number, change: Partial<Draft>) => setDrafts(entries.map(d => d.key === key ? { ...d, ...change } : d));
  return <Form label="Propose manual match" disabled={!!result.errors.length || !source || options.isPlaceholderData} submit={async data => {
    if (result.errors.length || !source) throw new Error('Review the allocation legs.');
    await submit({ Kind: 'manual_match', ExceptionID: row.id, RelationshipID: row.relationship_id,
      Rationale: get(data, 'Rationale'), Legs: result.legs });
  }}>
    <label className="field"><span>Find evidence</span><input type="search" maxLength={100} value={query}
      onChange={event => setQuery(event.target.value)} placeholder="Source, reference or account" /></label>
    {options.hasNextPage && <button className="button" type="button" disabled={options.isFetchingNextPage} onClick={() => options.fetchNextPage()}>Load more evidence</button>}
    {entries.map(({key, evidence, value}, i) => {
      const available = choices.filter(item => !entries.some(other => other.key !== key && other.evidence?.id === item.id));
      if (evidence && !available.some(e => e.id === evidence.id)) available.unshift(evidence);
      return <fieldset className="allocation-leg" key={key}>
        <legend>Leg {i + 1}{evidence && ' · ' + label(evidence.side)}</legend>
        {key !== 1 && <label className="field"><span>Evidence for leg {i + 1}</span>
          <select value={evidence?.id ?? ''} required onChange={event => {
            const selected = available.find(item => String(item.id) === event.target.value);
            update(key, { evidence: selected, value: selected ? decimal(BigInt(selected.remaining), currency) : '' });
          }}>
            <option value="">Select evidence…</option>
            {available.map(item => <option key={item.id} value={item.id}>{describe(item)}</option>)}
          </select>
        </label>}
        {evidence && <p>{evidence.account} · {evidence.source_id || '#' + evidence.id} · {evidence.reference || 'No reference'} · {date(evidence.effective)}<br />
          Remaining <strong>{amount(evidence.remaining, currency)}</strong></p>}
        <label className="field"><span>Signed amount {i + 1} ({currency})</span>
          <input required value={value} maxLength={64} onChange={event => update(key,{value:event.target.value})} /></label>
        {i > 0 && entries.length > 2 && <button type="button" className="button" onClick={() => setDrafts(entries.filter(d => d.key !== key))}>Remove leg {i + 1}</button>}
      </fieldset>;
    })}
    <button className="button" type="button" disabled={entries.length >= 60} onClick={() => {
      setDrafts([...entries, { key: nextKey, value: '' }]); setNextKey(nextKey + 1);
    }}>Add leg</button>
    <div aria-live="polite" className="allocation-totals">
      <p>Left {amount(String(result.left),currency)} · Right {amount(String(result.right),currency)}</p>
      <strong>Difference {amount(String(result.left - result.right),currency)}</strong>
      {result.errors.map(message => <p key={message}>{message}</p>)}
    </div>
    <Field title="Rationale" name="Rationale" type="textarea" note="An independent approver must review these legs before posting." />
  </Form>;
}
