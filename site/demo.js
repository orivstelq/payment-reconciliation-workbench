'use strict';
// Only display recorded API data. All monetary values here are USD minor-unit strings.
const byId = id => document.getElementById(id);
const search = document.querySelector('input');
const filter = document.querySelector('select');
function element(tag, value) {
  const node = document.createElement(tag);
  if (value != null) node.textContent = String(value);
  return node;
}
function link(value, url) {
  const a = element('a', value);
  a.href = url;
  return a;
}
function usd(value) {
  if (!/^-?\d+$/.test(value)) return '—';
  const digits = value.replace('-', '').padStart(3, '0');
  return (value.startsWith('-') ? '−' : '') + digits.slice(0,-2) + '.' + digits.slice(-2) + ' USD';
}
const label = str => str.replaceAll('_',' ').replace(/^./, c => c.toUpperCase());
function fields(data) {
  const dl = element('dl');
  for (const [key, value] of Object.entries(data)) {
    dl.append(element('dt', key), element('dd', value ?? '—'));
  }
  return dl;
}
function start(data) {
  const source = id => data.events.find(e => e.id === id);
  const ref = id => link(source(id).source_id, '#events/' + id);
  const group = (title, ...children) => [element('h3',title), ...children];
  const views = {
    events: ['Activity', ['Source ID','Event','Booked net','Date','Account'],
      e => [e.source_id,label(e.category),usd(e.units),e.effective.slice(0,10),e.account],
      e => [
        fields({Account:e.account,Event:label(e.category),Reference:e.reference || '—',Batch:e.import_id,Row:e.row_number,Gross:usd(e.body.Gross),Fee:usd(e.body.Fee),Net:usd(e.units)}),
        ...data.matches.filter(m=>m.trace.EvidenceIDs.includes(e.id)).flatMap(m=>group(m.relationship,link('Match #'+m.id+' · '+label(m.trace.Pass),'#matches/'+m.id),
          ...m.legs.filter(l=>l.evidence_id!==e.id).map(l=>{const div=element('div');div.append(ref(l.evidence_id));return div;}))),
        ...data.exceptions.filter(x=>x.evidence_id===e.id).map(x=>link(label(x.kind),'#exceptions/'+x.id))
      ]],
    matches: ['Matches',['Group','Stage','Signed total','Decision'],
      m=>['Match #'+m.id,m.relationship,usd(m.trace.LeftAmount),label(m.trace.Pass)],
      m=>[fields({Rule:m.trace.RuleID,Run:m.job_id,Outcome:label(m.trace.Outcome),Source:label(m.trace.Provenance)}),
        element('p',m.trace.Predicates.join(' · ')),...group('Signed allocations',...m.legs.flatMap(l=>[ref(l.evidence_id),fields({Side:label(l.side),Amount:usd(l.units)})]))]],
    exceptions: ['Exceptions',['Finding','Status','Source','Net / fee delta'],
      x=>[label(x.kind),label(x.status),x.source_id,usd(x.units)],
      x=>[fields({Status:label(x.status),Source:x.source_id,Rule:x.detail.RuleID,Priority:x.severity}),
        ...(x.kind==='fee_variance' ? group('Fee contract #'+x.detail.FeeScheduleID,fields({Observed:usd(x.detail.LeftAmount),Expected:usd(x.detail.RightAmount),Difference:usd(x.units)})) : []),
        ...(x.kind==='missing_in_bank' ? group('Missing deposit',element('p','No bank allocation for this payout. The adjustment was reversed.')) : []),
        ...group(x.detail.Ambiguous?'Competing evidence':'Related records',...x.detail.EvidenceIDs.flatMap(id=>[ref(id),fields({Net:usd(source(id).units),Reference:source(id).reference})])),
        ...x.notes.map(n=>element('p',n.note)),...data.approvals.filter(a=>a.exception_id===x.id).map(a=>link('Review '+label(a.kind),'#approvals/'+a.id))]],
    approvals: ['Decisions',['Proposal','Status','Maker','Checker'],
      a=>[label(a.kind),label(a.status),a.maker_name,a.checker_name || 'Pending'],
      a=>[fields({Maker:a.maker_name,Checker:a.checker_name,Status:label(a.status)}),element('p',a.rationale),element('p',a.decision_rationale),
        ...(a.details.Legs || []).flatMap(l=>group('Proposed '+l.Side+' leg',ref(l.EvidenceID),fields({Amount:usd(l.Units)}))),
        ...data.journal.filter(j=>j.proposal_id===a.id).flatMap(j=>group('Journal #'+j.id,fields({Debit:j.debit,Credit:j.credit,Amount:usd(j.units),'Reverses entry':j.reversal_of}))),
        ...data.journal.filter(j=>j.reversal_of && (j.id===a.details.OriginalID || data.journal.some(k=>k.id===j.reversal_of && k.proposal_id===a.id))).map(j=>link('Review reversal','#approvals/'+j.proposal_id))]],
    runs: ['Runs',['Run','Stage','Matches','Findings'],
      r=>['Run #'+r.id,r.relationship,r.result.matches,r.result.findings],
      r=>[fields({From:r.date_from.slice(0,10),'Until (exclusive)':r.date_to.slice(0,10),Rule:r.rule_id,Cutoff:r.cutoff,State:r.status}),
        ...r.result.balances.flatMap(b=>group(label(b.Side)+' · '+b.Sign,fields({Source:usd(b.SourceUnits),Prior:usd(b.PriorUnits),New:usd(b.NewUnits),Unresolved:usd(b.UnresolvedUnits)})))]],
    periods: ['Close',['Period','State','From','Until (exclusive)'],
      p=>[p.relationship,label(p.status),p.date_from.slice(0,10),p.date_to.slice(0,10)],
      p=>[fields({Snapshot:p.snapshot_id,Sequence:data.checkpoint.Sequence}),...group('Close checkpoint',element('code',data.checkpoint.Hash),element('p','The archive contains the earlier closed period and the synthetic audit history up to this checkpoint. Subsequent runs are outside the snapshot.'),link('Download synthetic evidence ZIP','sample/evidence.zip'),element('br'),link('Verification instructions','guide.html#verify-the-sample'))]]
  };
  const defaults = {events:4,exceptions:1};
  let current;
  for (const [key,[name]] of Object.entries(views)) {
    const tab=link(name,'#'+key);
    tab.onclick=event=>{
      event.preventDefault();
      history.pushState(null,'',tab.hash);
      render(true);
    };
    byId('tabs').append(tab);
  }
  function render(reset=false) {
    const [name,id] = location.hash.slice(1).split('/');
    const key = Object.hasOwn(views,name) ? name : 'events';
    const [title,columns,cells,detail] = views[key];
    if (current!==key || reset) {
      current=key;
      search.value='';
      filter.replaceChildren(new Option('All '+title.toLowerCase(),''));
      for (const value of new Set(data[key].map(item=>cells(item)[1]))) filter.add(new Option(value,value));
    }
    for (const a of byId('tabs').children) {
      if (a.hash==='#'+key) a.setAttribute('aria-current','page');
      else a.removeAttribute('aria-current');
    }
    const result = data[key].filter(item=>(!filter.value || cells(item)[1]===filter.value) &&
      cells(item).join(' ').toLowerCase().includes(search.value.trim().toLowerCase()));
    const selected=result.find(item=>String(item.id)===(id || String(defaults[key]))) || result[0];
    const table=element('table');
    table.setAttribute('aria-label',title);
    const header=table.createTHead().insertRow();
    columns.forEach(c=>header.append(element('th',c)));
    const body=table.createTBody();
    for (const item of result) {
      const tr=body.insertRow();
      if (selected===item) tr.className='selected';
      cells(item).forEach((value,i)=>{
        const td=tr.insertCell();
        if (i===0) {
          const a=link(value,'#'+key+'/'+item.id);
          a.onclick=()=>{if(a.hash===location.hash) focusInspector();};
          td.append(a);
        } else td.textContent=value;
      });
    }
    byId('list').replaceChildren(table);
    byId('count').textContent=result.length+' of '+data[key].length+' records';
    byId('inspect').replaceChildren(...(selected ? [element('h2',cells(selected)[0]), ...detail(selected)] : [element('p','No records match. Clear the search or filter.')]));
  }
  function focusInspector(){
    const h=byId('inspect').querySelector('h2');
    if (h) { h.tabIndex=-1; h.focus({preventScroll:true}); if(matchMedia('(max-width:860px)').matches) h.scrollIntoView({block:'center'}); }
  }
  window.onhashchange=()=>{render(!location.hash.includes('/')); if(location.hash.includes('/')) focusInspector();};
  search.oninput=()=>render();
  filter.onchange=()=>render();
  render();
}
fetch('sample/recording.json').then(response=>response.json()).then(start).catch(()=>{
  byId('count').textContent='The recording could not be loaded. Reload this page to retry.';
});
