import { useEffect, useState, type FormEvent } from 'react';
import { createRoot } from 'react-dom/client';
import { QueryClient, QueryClientProvider, useQuery, useQueryClient } from '@tanstack/react-query';
import { Activity, ArrowDownUp, BookOpen, CheckCheck, ChevronDown, FileCheck2, Fingerprint, GitCompareArrows, History, Landmark, ListFilter, LogOut, Menu, PanelTop, Settings2, ShieldCheck, Upload, Workflow, X } from 'lucide-react';
import { api, type Session, type User, post, get } from './api';
import { Busy, ErrorLine, Field, isOperator } from './ui';
import { ImportView } from './import-view';
import { ConfigView, DataView, Operations, Overview, ReplayView } from './views';
import { version } from '../package.json';
import './style.css';

const navigation = [
  { label: 'Workbench', items: [
    { page: 'overview', title: 'Close overview', icon: PanelTop },
    { page: 'imports', title: 'Import workbench', icon: Upload },
    { page: 'events', title: 'Transactions', icon: ArrowDownUp },
    { page: 'settlements', title: 'Settlements', icon: Landmark },
  ] },
  { label: 'Reconciliation', items: [
    { page: 'runs', title: 'Reconciliation runs', icon: Workflow },
    { page: 'matches', title: 'Matches', icon: GitCompareArrows },
    { page: 'exceptions', title: 'Exception queue', icon: ListFilter },
    { page: 'approvals', title: 'Approvals', icon: CheckCheck },
    { page: 'journal', title: 'Adjustment journal', icon: BookOpen },
  ] },
  { label: 'Controls', items: [
    { page: 'periods', title: 'Close management', icon: FileCheck2 },
    { page: 'replay', title: 'Historical replay', icon: History },
    { page: 'audit', title: 'Audit explorer', icon: Fingerprint },
    { page: 'operations', title: 'Operations', icon: Activity },
    { page: 'accounts', title: 'Accounts & rules', icon: Settings2 },
    { page: 'users', title: 'Access management', icon: ShieldCheck },
  ] },
];
const titles = Object.fromEntries(navigation.flatMap(group => group.items.map(item => [item.page, item.title])));
function Brand() {
  return <div className="brand">Recon Workbench</div>;
}

function AuthView({ session }: { session: Session }) {
  const client = useQueryClient();
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<unknown>();
  const setup = session.NeedsSetup;
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setPending(true); setError(null);
    try {
      const credentials = { Username: get(data, 'Username'), Password: String(data.get('Password') ?? '') };
      if (setup) await post('bootstrap', { ...credentials, Name: get(data, 'Name') }, undefined,
        session.RequiresSetupToken ? { 'X-Bootstrap-Token': get(data, 'Token') } : undefined);
      await post('login', credentials);
      await client.invalidateQueries({ queryKey: ['session'] });
    } catch (problem) { setError(problem); }
    finally { setPending(false); }
  }
  return <main className="auth-shell">
    <section className="auth-card">
        <Brand />
        <h1>{setup ? 'Set up your workspace' : 'Sign in'}</h1>
        <p>{setup ? 'Create the first administrator account.' : session.Name}</p>
        <form className="form" onSubmit={submit}>
          {setup && <Field title="Workspace name" name="Name" placeholder="e.g. Acme Finance" />}
          <Field title="Username" name="Username" placeholder="e.g. finance.admin" />
          <Field title="Password" name="Password" type="password" note={setup ? 'Use at least 14 characters.' : undefined} />
          {setup && session.RequiresSetupToken && <Field title="Workspace setup token" name="Token" type="password" />}
          <ErrorLine error={error} />
          <button type="submit" className="button primary auth-submit" disabled={pending}>{pending ? 'Working…' : setup ? 'Create workspace' : 'Sign in'}</button>
        </form>
    </section>
  </main>;
}

function currentPage() {
  const page = window.location.hash.replace(/^#\/?/, '').split('/')[0];
  return Object.hasOwn(titles, page) ? page : 'overview';
}

function App() {
  const [page, setPage] = useState(currentPage);
  const [menu, setMenu] = useState(false);
  const [accountMenu, setAccountMenu] = useState(false);
  const [logoutError, setLogoutError] = useState<unknown>();
  const client = useQueryClient();
  const session = useQuery({ queryKey: ['session'], queryFn: () => api<Session>('session'), retry: false });
  useEffect(() => {
    function update() { setPage(currentPage()); setMenu(false); window.scrollTo(0, 0); }
    window.addEventListener('hashchange', update);
    return () => window.removeEventListener('hashchange', update);
  }, []);
  if (session.isPending) return <main className="app-loading"><Busy /></main>;
  if (session.error || !session.data) return <main className="app-loading"><ErrorLine error={session.error} /><button className="button" onClick={() => session.refetch()}>Retry connection</button></main>;
  const user = session.data.User;
  if (!user) return <AuthView session={session.data} />;
  const shownPage = page === 'users' && user.Role !== 'administrator' ? 'overview' : page;
  async function signOut(user: User) {
    try { await post('logout', {}, user); setAccountMenu(false); client.clear(); }
    catch (error) { setLogoutError(error); }
  }
  const content = (key: string) => {
    switch (key) {
      case 'overview': return <Overview user={user} />;
      case 'imports': return <ImportView user={user} />;
      case 'accounts': return <ConfigView user={user} />;
      case 'replay': return <ReplayView user={user} />;
      case 'operations': return <Operations />;
      default: return <DataView resource={key} user={user} />;
    }
  };
  return <div className="workspace">
    <a href="#main" className="skip" onClick={event => { event.preventDefault(); document.getElementById('main')?.focus(); }}>Skip to content</a>
    {menu && <button className="nav-shade" onClick={() => setMenu(false)} aria-label="Close navigation" />}
    <aside className={'sidebar ' + (menu ? 'visible' : '')}>
      <a href="#/overview" className="brand-link"><Brand /></a>
      <div className="workspace-name">{session.data.Name}</div>
      <nav aria-label="Workspace navigation">{navigation.map(group => <div className="nav-group" key={group.label}>
        <p>{group.label}</p>{group.items.filter(item => item.page !== 'users' || user.Role === 'administrator').map(item =>
          <a key={item.page} href={'#/' + item.page} aria-current={shownPage === item.page ? 'page' : undefined}>
            <item.icon size={16} strokeWidth={1.65} /><span>{item.title}</span>
          </a>)}
      </div>)}</nav>
      <div className="sidebar-foot"><span className="online" /> Local workspace <span className="version">v{version}</span></div>
    </aside>
    <div className="app-body">
      <header className="topbar">
        <button className="icon-button menu-toggle" type="button" onClick={() => setMenu(!menu)} aria-label="Toggle navigation" aria-expanded={menu}>{menu ? <X size={20} /> : <Menu size={20} />}</button>
        <h1>{titles[shownPage]}</h1>
        <div className="topbar-right">
          {shownPage === 'overview' && isOperator(user) && <a className="button primary" href="#/imports"><Upload size={15} /> Import evidence</a>}
          <button className="user-menu" type="button" onClick={() => setAccountMenu(!accountMenu)} aria-expanded={accountMenu}>
            <span className="avatar">{user.Username.slice(0, 2).toUpperCase()}</span><span className="username">{user.Username}</span><ChevronDown size={14} />
          </button>
          {accountMenu && <div className="account-popover"><span className="role">{user.Role}</span><ErrorLine error={logoutError} /><button className="button" onClick={() => signOut(user)}><LogOut size={15} /> Sign out</button></div>}
        </div>
      </header>
      <main className="content" aria-label={titles[shownPage]} id="main" tabIndex={-1}>
        <div className="page-content" key={shownPage}>{content(shownPage)}</div>
      </main>
    </div>
  </div>;
}

const client = new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: 400, refetchOnWindowFocus: false } } });
createRoot(document.getElementById('root')!).render(<QueryClientProvider client={client}><App /></QueryClientProvider>);
