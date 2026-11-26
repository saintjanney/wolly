'use client';
import { useEffect, useState, type FormEvent } from 'react';
import { createAccountClient, createPublishingClient, ApiError, type Account, type PublishingDraft, type PublishingDraftRequest, type PublishingProfile, type PublishingSeries, type PublishingTitleView, type PublishingReadiness } from '@wolly/api-client';
const api = createPublishingClient();
const empty: PublishingDraftRequest = { name: '', description: '', author: '', language: 'en', category: 'novel', editionLabel: 'First edition', seriesId: '', seriesPosition: 1, version: 0 };
const message = (e: unknown) => e instanceof Error ? e.message : 'Please retry.';
export function CreatorWorkspace() {
    const [account, setAccount] = useState<Account | null>(null), [loaded, setLoaded] = useState(false), [error, setError] = useState(''), [notice, setNotice] = useState(''), [busy, setBusy] = useState(false), [profile, setProfile] = useState<PublishingProfile>({ displayName: '', bio: '', version: 0 }), [titles, setTitles] = useState<PublishingDraft[]>([]), [series, setSeries] = useState<PublishingSeries[]>([]), [view, setView] = useState<PublishingTitleView | null>(null), [draft, setDraft] = useState(empty), [readiness, setReadiness] = useState<PublishingReadiness | null>(null), [previewOpened, setPreviewOpened] = useState(false);
    async function loadTitle(id: string) { const [v, r] = await Promise.all([api.title(id), api.readiness(id)]); setView(v); setDraft(v.draft); setReadiness(r); }
    async function refresh() { const a = (await createAccountClient().session()).data; setAccount(a); if (a.creatorEnabled) {
        const [p, t, s] = await Promise.all([api.profile(), api.titles(), api.series()]);
        setProfile(p);
        setTitles(t);
        setSeries(s);
    } }
    async function run(fn: () => Promise<void>) { setBusy(true); setError(''); setNotice(''); try {
        await fn();
    }
    catch (e) {
        setError(message(e));
    }
    finally {
        setBusy(false);
    } }
    useEffect(() => { let active = true; refresh().catch(e => { if (!active)
        return; if (e instanceof ApiError && e.status === 401)
        window.location.replace('/sign-in');
    else
        setError(message(e)); }).finally(() => { if (active)
        setLoaded(true); }); return () => { active = false; }; }, []);
    useEffect(() => { if (!view?.job || !['queued', 'processing'].includes(view.job.status))
        return; let active = true; const timer = setInterval(() => { api.title(view.draft.id).then(async (v) => { if (v.job?.status === 'ready' || v.job?.status === 'failed') {
        const r = await api.readiness(v.draft.id);
        if (!active)
            return;
        setReadiness(r);
    } if (active)
        setView(v); }).catch(e => { if (active)
        setError(message(e)); }); }, 2500); return () => { active = false; clearInterval(timer); }; }, [view?.draft.id, view?.job?.status]);
    async function open(id: string) { setPreviewOpened(false); await loadTitle(id); }
    const locked = view?.review?.status === 'pending';
    function metadata(e: FormEvent<HTMLFormElement>) { e.preventDefault(); void run(async () => { const saved = view ? await api.saveTitle(view.draft.id, draft) : await api.createTitle(draft); setPreviewOpened(false); await loadTitle(saved.id); setTitles(await api.titles()); setNotice('Draft saved.'); }); }
    function upload(kind: 'cover' | 'manuscript', file: File | undefined) { if (!file || !view)
        return; void run(async () => { const v = await api.upload(view.draft.id, kind, file, view.draft.version); setView(v); setDraft(v.draft); setReadiness(await api.readiness(v.draft.id)); setPreviewOpened(false); setNotice(kind === 'cover' ? 'Cover uploaded.' : 'Manuscript uploaded. Processing continues in the background.'); }); }
    if (!loaded)
        return <main><p role="status">Opening Creator Hub…</p></main>;
    return <main className="creator-workspace"><header><a className="brand" href="/">wolly <span>Creator Hub</span></a><button disabled={busy} onClick={() => void run(async () => { await createAccountClient().logout(); window.location.replace('/sign-in'); })}>Sign out</button></header>{error && <p role="alert">{error} <button disabled={busy} onClick={() => void run(async () => { await refresh(); if (view)
        await loadTitle(view.draft.id); })}>Reload</button></p>}{notice && <p role="status">{notice}</p>}
 {!account ? <section><h1>Sign in to Creator Hub</h1><a href="/sign-in">Sign in</a></section> : !account.creatorEnabled ? <section><h1>Welcome, {account.firstName}</h1><p>Your reader account is ready. Creator mode needs to be activated by Wolly staff before you can publish. Contact Wolly to request activation, then reload this page.</p><button onClick={() => void run(refresh)}>Check activation</button></section> : <>
 <div className="workspace-intro"><p className="eyebrow">From manuscript to first reader</p><h1>Your publishing desk</h1><p>Create an ebook, review its pages and submit it for Wolly’s free reading catalogue.</p></div>
 <div className="publishing-grid"><aside><section><h2>Creator profile</h2><form onSubmit={e => { e.preventDefault(); void run(async () => { setProfile(await api.saveProfile(profile)); if (view)
            setReadiness(await api.readiness(view.draft.id)); setNotice('Creator profile saved.'); }); }}><label>Public creator name<input required maxLength={200} value={profile.displayName} onChange={e => setProfile({ ...profile, displayName: e.target.value })}/></label><label>Biography<textarea maxLength={3000} value={profile.bio} onChange={e => setProfile({ ...profile, bio: e.target.value })}/></label><button disabled={busy}>Save profile</button></form></section><section><h2>Your titles</h2><button disabled={busy} onClick={() => { setView(null); setDraft(empty); setReadiness(null); setPreviewOpened(false); }}>New title</button><ul className="title-list">{titles.map(t => <li key={t.id}><button disabled={busy} onClick={() => void run(() => open(t.id))}>{t.name || 'Untitled draft'}<small>{t.language} · {t.editionLabel}</small></button></li>)}</ul>{titles.length === 0 && <p>Your first title starts here.</p>}</section><section><h2>Series (optional)</h2><form onSubmit={e => { e.preventDefault(); const form = e.currentTarget; const name = String(new FormData(form).get('name')); void run(async () => { await api.createSeries(name); setSeries(await api.series()); form.reset(); setNotice('Series created.'); }); }}><label>Series name<input name="name" maxLength={200} required/></label><button disabled={busy}>Create series</button></form></section></aside>
 <div><section><p className="eyebrow">1 · Describe your book</p><h2>{view ? 'Edit title draft' : 'Start a title'}</h2>{view && <p className="status-pill">{locked ? 'Awaiting staff review' : view.publication ? 'Published · revisions remain private' : 'Private draft'}</p>}{view?.review?.reason && <p><strong>Staff feedback:</strong> {view.review.reason}</p>}{view?.publication && <p>Live publication: {view.publication.state}. Changes here reach readers only after a new approval.</p>}
 <form onSubmit={metadata}><fieldset disabled={busy || locked}><label>Title<input required maxLength={300} value={draft.name} onChange={e => setDraft({ ...draft, name: e.target.value })}/></label><label>Author credit<input required maxLength={300} value={draft.author} onChange={e => setDraft({ ...draft, author: e.target.value })}/></label><label>Description<textarea required maxLength={10000} value={draft.description} onChange={e => setDraft({ ...draft, description: e.target.value })}/></label><div className="field-pair"><label>Language code<input required placeholder="en, fr, tw…" pattern="[a-z]{2,3}(-[A-Za-z0-9]{2,8})*" value={draft.language} onChange={e => setDraft({ ...draft, language: e.target.value })}/></label><label>Edition label<input required maxLength={100} value={draft.editionLabel} onChange={e => setDraft({ ...draft, editionLabel: e.target.value })}/></label></div><label>Book category<select value={draft.category} onChange={e => setDraft({ ...draft, category: e.target.value })}>{['novel', 'textbook', 'monograph', 'reference', 'anthology', 'short_story'].map(k => <option key={k} value={k}>{k.replace('_', ' ')}</option>)}</select></label><label>Series<select value={draft.seriesId} onChange={e => setDraft({ ...draft, seriesId: e.target.value })}><option value="">Standalone title</option>{series.map(s => <option key={s.id} value={s.id}>{s.name}</option>)}</select></label>{draft.seriesId && <label>Position in series<input type="number" min={1} value={draft.seriesPosition} onChange={e => setDraft({ ...draft, seriesPosition: Number(e.target.value) })}/></label>}<p>Save metadata before uploading. Changing the title, author, language or description requires a fresh manuscript upload.</p><button>{view ? 'Save draft' : 'Create draft'}</button></fieldset></form></section>
 {view && <><section><p className="eyebrow">2 · Upload and preview</p><h2>Your ebook files</h2><p>DOCX, Markdown, TXT, PDF or EPUB · up to 50 MiB. Keep a copy of your original. Direct EPUBs are imported into a reading PDF; layout may change. PDF uploads keep their page layout.</p><label>Manuscript<input key={`manuscript-${view.draft.version}`} type="file" accept=".docx,.md,.markdown,.txt,.pdf,.epub" disabled={busy || locked} onChange={e => upload('manuscript', e.target.files?.[0])}/></label><label>Cover · PNG or JPEG, up to 10 MiB<input key={`cover-${view.draft.version}`} type="file" accept="image/png,image/jpeg" disabled={busy || locked} onChange={e => upload('cover', e.target.files?.[0])}/></label>{view.draft.coverId && <img className="book-cover" src={`/api/v1/creator/titles/${view.draft.id}/cover?v=${view.draft.version}`} alt="Uploaded book cover"/>}{view.job && <p role="status">Processing: {view.job.status}{view.job.status === 'failed' ? ` — ${view.job.error}` : ''}</p>}{view.job?.status === 'ready' && <><p>{view.job.report.pageCount} pages · {view.job.report.sourceFormat.toUpperCase()} source</p><a className="button-link" target="_blank" rel="noreferrer" href={`/api/v1/creator/titles/${view.draft.id}/preview`} onClick={() => setPreviewOpened(true)}>Open complete preview ↗</a></>}{readiness?.warnings.map((w, i) => <p className="conversion-warning" key={i}>{w}</p>)}</section>
 <section><p className="eyebrow">3 · Submit for review</p><h2>Ready for your first readers?</h2>{readiness?.issues.length ? <ul>{readiness.issues.map(i => <li key={i}>{i}</li>)}</ul> : <p>Profile, metadata, cover and reading file are ready.</p>}<button disabled={busy} onClick={() => void run(() => loadTitle(view.draft.id))}>Refresh readiness</button><p>Offer: <strong>Free reading</strong>. Purchase and subscription offers will be added in a later release.</p><form key={`${view.draft.version}-${readiness?.previewHash}`} onSubmit={e => { e.preventDefault(); if (!readiness)
                return; void run(async () => { await api.submit(view.draft.id, { version: readiness.version, agreementVersion: readiness.agreementVersion, previewHash: readiness.previewHash, rightsConfirmed: true, previewConfirmed: true, offer: 'free' }); await loadTitle(view.draft.id); setNotice('Submitted. Wolly staff will review this exact copy before it becomes available to readers.'); }); }}><p className="agreement">{readiness?.agreementText}</p><label className="check"><input type="checkbox" required disabled={locked}/> I hold the required worldwide rights, including the cover and this translation.</label><label className="check"><input type="checkbox" required disabled={locked || !previewOpened}/> I have opened and checked the complete preview and accept the free distribution terms above.</label>{!previewOpened && !locked && <p>Open the complete preview to enable confirmation.</p>}<button disabled={busy || locked || !readiness?.ready || !previewOpened}>Submit for staff review</button></form></section></>}
 </div></div></>}
 </main>;
}
