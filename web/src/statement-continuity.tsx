import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { amount, api, label, text, type Row, type StatementBalance } from './api';
import { Busy, Empty, ErrorLine, Pages } from './ui';

type Statement = {
  ImportID: number;
  Digest: string;
  Balance: StatementBalance;
  Source: { ID?: string; Electronic?: string; Legal?: string; From?: string; To?: string; OpeningDate?: string; ClosingDate?: string };
};
type Check = {
  Current: Statement;
  Previous?: Statement;
  Status: 'verified' | 'mismatch' | 'indeterminate';
  Difference?: string;
  Reason: string;
};

function Source({ statement }: { statement: Statement }) {
  const { ImportID, Digest, Balance, Source } = statement;
  return <details>
    <summary>{Source.ID ?? 'Batch #' + ImportID + ' · ' + Balance.Statement}</summary>
    <dl className="properties">
      <div><dt>Batch / statement</dt><dd>#{ImportID} / {Balance.Statement}</dd></div>
      <div><dt>Electronic / legal</dt><dd>{text(Source.Electronic)} / {text(Source.Legal)}</dd></div>
      <div><dt>From</dt><dd>{text(Source.From)}</dd></div>
      <div><dt>To</dt><dd>{text(Source.To)}</dd></div>
      <div><dt>Opening date</dt><dd>{text(Source.OpeningDate)}</dd></div>
      <div><dt>Closing date</dt><dd>{text(Source.ClosingDate)}</dd></div>
      <div><dt>Balance check</dt><dd>{label(Balance.Status)}</dd></div>
      <div><dt>SHA-256</dt><dd className="mono">{Digest}</dd></div>
    </dl>
  </details>;
}

const pageSize = 50;

function Checks({ account }: { account: string }) {
  const [page, setPage] = useState(0);
  const query = useQuery({
    queryKey: ['statement-continuity', account],
    queryFn: () => api<Check[]>('accounts/' + account + '/statement-continuity'),
  });
  if (query.isPending) return <Busy />;
  if (query.error) return <ErrorLine error={query.error} />;
  if (!query.data.length) return <Empty title="No statements">No confirmed camt.053 statements for this bank account.</Empty>;
  return <>
    <div className="table-scroll"><table className="continuity">
      <caption className="sr">Statement continuity</caption>
      <thead><tr><th>Previous statement</th><th>Closing</th><th>Current statement</th><th>Opening</th><th>Difference</th><th>Outcome</th></tr></thead>
      <tbody>{query.data.slice(page * pageSize, (page + 1) * pageSize).map(({ Current, Previous, Difference, Status, Reason }) =>
        <tr key={Current.ImportID + '/' + Current.Balance.Statement}>
          <td>{Previous ? <Source statement={Previous} /> : '—'}</td>
          <td className="mono">{amount(Previous?.Balance.Closing, Previous?.Balance.Currency)}</td>
          <td><Source statement={Current} /></td>
          <td className="mono">{amount(Current.Balance.Opening, Current.Balance.Currency)}</td>
          <td className="mono">{amount(Difference, Current.Balance.Currency)}</td>
          <td><span className={'pill ' + (Status === 'verified' ? 'good' : Status === 'mismatch' ? 'bad' : 'plain')}>{label(Status)}</span>
            <p>{Reason}</p></td>
        </tr>)}</tbody>
    </table></div>
    {query.data.length > pageSize && <Pages depth={page} more={(page + 1) * pageSize < query.data.length}
      previous={() => setPage(page - 1)} next={() => setPage(page + 1)} />}
  </>;
}

export function StatementContinuity({ accounts }: { accounts: Row[] }) {
  const banks = accounts.filter(row => row.kind === 'bank');
  const [account, setAccount] = useState('');
  if (!banks.length) return null;
  return <section className="panel">
    <div className="panel-heading"><div><h2>Statement continuity</h2>
      <p>Opening minus previous closing, by currency. For included statements, a balance mismatch or a detected sequence discrepancy blocks close. Unavailable evidence alone does not. Matching balances do not prove report coverage.</p></div></div>
    <div className="panel-body"><label className="field"><span>Bank account for continuity</span>
      <select value={account} onChange={event => setAccount(event.target.value)}>
        <option value="">Select a bank account…</option>
        {banks.map(bank => <option key={bank.id} value={bank.id}>{text(bank.entity)} · {text(bank.label)}</option>)}
      </select></label></div>
    {account && <Checks key={account} account={account} />}
  </section>;
}
