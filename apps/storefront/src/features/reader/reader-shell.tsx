'use client';
import Link from 'next/link';
import {usePathname} from 'next/navigation';
import {useState, type ReactNode} from 'react';
import {createAccountClient} from '@wolly/api-client';

export function ReaderShell({name, children}: {name: string; children: ReactNode}) {
  const path = usePathname();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  async function signOut() {
    setBusy(true); setError('');
    try { await createAccountClient().logout(); window.location.replace('/sign-in'); }
    catch (e) { setError(e instanceof Error ? e.message : 'Unable to sign out. Please retry.'); setBusy(false); }
  }
  if(path.startsWith('/reader/books/')) return <div id="reader-content" className="reading-room-root">{children}</div>;
  return <div className="reader-app">
    <a className="skip-link" href="#reader-content">Skip to content</a>
    <header className="reader-header">
      <Link className="wordmark" href="/reader">wolly<span className="reader-label">Web Reader</span></Link>
      <div className="reader-account"><span className="avatar" aria-hidden="true">{name.charAt(0).toUpperCase()}</span><span className="reader-name">{name}</span><button className="quiet-button" aria-label="Sign out" disabled={busy} onClick={()=>void signOut()}>{busy ? 'Signing out…' : 'Sign out'}</button></div>
    </header>
    <div className="reader-frame">
      <aside className="reader-sidebar"><p className="nav-label">Your reading space</p><nav aria-label="Web Reader"><Link href="/reader" aria-current={path === '/reader' ? 'page' : undefined}><span aria-hidden="true">▤</span>My library</Link><Link href="/reader/store" aria-current={path === '/reader/store' ? 'page' : undefined}><span aria-hidden="true">⌑</span>Store</Link></nav><p className="sidebar-note">A little time.<br/>A whole new world.</p></aside>
      <main id="reader-content" className="reader-main">{error && <p role="alert" className="reader-error">{error}</p>}{children}</main>
    </div>
  </div>;
}
