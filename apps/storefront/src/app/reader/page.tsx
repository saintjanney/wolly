import Link from 'next/link';
import {redirect} from 'next/navigation';
import {ConnectionRecovery} from '../../features/reader/connection-recovery';
import {readerSession} from '../../features/reader/session';
export default async function Library() {
  const {account, unavailable} = await readerSession();
  if (unavailable) return <ConnectionRecovery/>;
  if (!account) redirect('/sign-in?next=/reader');
  return <>
    <div className="reader-page-heading"><p className="eyebrow">Make room for a good read</p><h1>Welcome, {account.firstName}.</h1><p>Your stories, your pace. This is your reading space.</p></div>
    <div className="section-heading"><h2>My library</h2><span>Your next chapter starts here</span></div>
    <section className="library-welcome"><div className="paper-art" aria-hidden="true"><div className="paper-page left-page"/><div className="paper-page right-page"/></div><p className="eyebrow">A place for every chapter</p><h2>Your library is taking shape.</h2><p>This is where your books and reading progress will live. We’re preparing your library and the first titles for Wolly.</p><Link className="primary-link" href="/reader/store">Explore the Store <span aria-hidden="true">↗</span></Link></section>
    <div className="reader-footnote"><span aria-hidden="true">✦</span><p>Discover something new. Return to something you love.</p></div>
  </>;
}
