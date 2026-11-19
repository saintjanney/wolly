import {redirect} from 'next/navigation';
import {readerSession} from '../../../features/reader/session';
import {ConnectionRecovery} from '../../../features/reader/connection-recovery';
export const metadata = {title: 'Store — Wolly Web Reader'};
export default async function Store() {
  const {account, unavailable} = await readerSession();
  if (unavailable) return <ConnectionRecovery/>;
  if (!account) redirect('/sign-in?next=/reader/store');
  return <>
    <div className="reader-page-heading"><p className="eyebrow">Find your next chapter</p><h1>Store</h1><p>A home for stories, ideas and the voices behind them.</p></div>
    <section className="store-intro"><div><p className="eyebrow">Something worth opening</p><h2>A world of reading.<br/>Coming to your shelf.</h2><p>We’re preparing the Wolly Store. When it opens, you’ll be able to browse published titles, choose your language and edition, and add content to your library.</p><span className="availability-label">Store opening soon</span></div><div className="store-art" aria-hidden="true"><span>STORIES<br/>IDEAS<br/>DISCOVERY</span></div></section>
    <div className="section-heading"><h2>Ways to make it yours</h2></div>
    <div className="offer-explainer"><article><span className="offer-number">01</span><h3>Discover free reads</h3><p>Explore titles made freely available by their creators.</p></article><article><span className="offer-number">02</span><h3>Buy and keep access</h3><p>A one-time purchase gives lifetime access to the content covered by your offer.</p></article><article><span className="offer-number">03</span><h3>Read with a subscription</h3><p>Access included titles for your paid subscription period. Availability depends on the creator’s offers.</p></article></div>
  </>;
}
