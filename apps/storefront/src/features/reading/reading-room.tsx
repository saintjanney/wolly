'use client';
import { useCallback, useEffect, useRef, useState } from 'react';
import { createPublishingClient, type ReaderEntry, type ReaderProgress } from '@wolly/api-client';
import {AudioRoom} from './audio-room';
import { EpubEngine, PdfEngine, type Appearance, type Chapter, type Engine, type ReadingPosition } from './engines';
const api = createPublishingClient();
const defaults: Appearance = { theme: 'paper', font: 'serif', size: 21, lineHeight: 1.7, zoom: 1 };
function Icon({ name }: {
    name: 'back' | 'contents' | 'left' | 'right' | 'close' | 'expand';
}) { const paths = { back: <path d="m14 6-6 6 6 6"/>, left: <path d="m14 6-6 6 6 6"/>, right: <path d="m10 6 6 6-6 6"/>, contents: <><path d="M8 6h12M8 12h12M8 18h12"/><path d="M3 6h.01M3 12h.01M3 18h.01"/></>, close: <path d="m6 6 12 12M18 6 6 18"/>, expand: <path d="M8 3H3v5m13-5h5v5M3 16v5h5m13-5v5h-5"/> }; return <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.65" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{paths[name]}</svg>; }
export function ReadBook({ id }: {
    id: string;
}) {
    const [entry, setEntry] = useState<ReaderEntry | null>(null), [error, setError] = useState(''), [attempt, setAttempt] = useState(0);
    useEffect(() => { let active = true; setEntry(null); setError(''); api.book(id).then(v => { if (active)
        setEntry(v); }).catch(e => { if (active)
        setError(e instanceof Error ? e.message : 'Unable to open this book.'); }); return () => { active = false; }; }, [id, attempt]);
    if (!entry)
        return <div className="reading-loading"><a href="/reader">← Library</a>{error ? <><h1>Unable to open this book</h1><p role="alert">{error}</p><button onClick={() => setAttempt(n => n + 1)}>Try again</button></> : <p role="status">Opening your book…</p>}</div>;
    if(entry.book.contentType==="audiobook")return <AudioRoom key={`${entry.book.publicationId}-${attempt}`} id={id} entry={entry} reload={()=>setAttempt(n=>n+1)}/>;
    return <ReadingRoom key={`${entry.book.publicationId}-${attempt}`} id={id} entry={entry} reload={() => setAttempt(n => n + 1)}/>;
}
function ReadingRoom({ id, entry, reload }: {
    id: string;
    entry: ReaderEntry;
    reload: () => void;
}) {
    const [appearance, setAppearance] = useState(defaults), [format, setFormat] = useState<'epub' | 'pdf'>(entry.book.formats.includes(entry.progress.format) ? entry.progress.format as 'epub' | 'pdf' : entry.book.defaultFormat as 'epub' | 'pdf'), [panel, setPanel] = useState<'contents' | 'appearance' | null>(null), [chapters, setChapters] = useState<Chapter[]>([]), [ready, setReady] = useState(false), [error, setError] = useState(''), [saveError, setSaveError] = useState(''), [saveStatus, setSaveStatus] = useState('Your place is saved'), [position, setPosition] = useState<ReadingPosition>({ format: entry.progress.format as 'pdf' | 'epub', location: entry.progress.location, progression: entry.progress.progression, page: entry.progress.page, label: '', chapter: '', atStart: entry.progress.progression === 0, atEnd: false }), [scrub, setScrub] = useState(entry.progress.progression), [turning, setTurning] = useState(false);
    const engine = useRef<Engine>(null), root = useRef<HTMLDivElement>(null), version = useRef(entry.progress.version), pending = useRef<ReadingPosition | null>(null), inflight = useRef<Promise<void> | null>(null), timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined), alive = useRef(true), current = useRef(position), conflicted = useRef(false), lastSaved = useRef(`${entry.progress.format}:${entry.progress.location}:${entry.progress.page}`);
    current.current = position;
    useEffect(() => { alive.current = true; try {
        const v = JSON.parse(localStorage.getItem('wolly-reading-appearance') ?? 'null');
        if (v && ['paper', 'sepia', 'dark'].includes(v.theme) && ['serif', 'sans'].includes(v.font))
            setAppearance({ theme: v.theme, font: v.font, size: Math.max(16, Math.min(30, Number(v.size) || 21)), lineHeight: Math.max(1.4, Math.min(2, Number(v.lineHeight) || 1.7)), zoom: Math.max(.75, Math.min(2, Number(v.zoom) || 1)) });
    }
    catch { /* Browser storage is optional. */ } return () => { alive.current = false; clearTimeout(timer.current); }; }, []);
    function changeAppearance(next: Appearance) { setAppearance(next); try {
        localStorage.setItem('wolly-reading-appearance', JSON.stringify(next));
    }
    catch { /* Keep reading when storage is unavailable. */ } }
    const drain = useCallback(async () => { if (inflight.current)
        return inflight.current; if (conflicted.current)
        return; const task = (async () => { while (pending.current) {
        const next = pending.current;
        pending.current = null;
        try {
            if (alive.current)
                setSaveStatus('Saving your place…');
            const value: ReaderProgress = await api.saveProgress(id, { publicationId: entry.book.publicationId, version: version.current, page: next.page, format: next.format, location: next.location, progression: next.progression });
            version.current = value.version;
            lastSaved.current = `${next.format}:${next.location}:${next.page}`;
            if (alive.current) {
                setSaveStatus('Your place is saved');
                setSaveError('');
            }
        }
        catch (e) {
            pending.current = pending.current ?? next;
            const code = e && typeof e === 'object' && 'code' in e ? e.code : '';
            if (code === 'stale_version' || code === 'publication_changed')
                conflicted.current = true;
            if (alive.current) {
                setSaveStatus('Place not saved');
                setSaveError(e instanceof Error ? e.message : 'Unable to save your place. Please retry.');
            }
            break;
        }
    } })(); inflight.current = task; try {
        await task;
    }
    finally {
        inflight.current = null;
    } }, [id, entry.book.publicationId]);
    const relocate = useCallback((next: ReadingPosition) => { if (!alive.current)
        return; setPosition(next); setScrub(next.progression); if (lastSaved.current === `${next.format}:${next.location}:${next.page}`)
        return; pending.current = next; clearTimeout(timer.current); timer.current = setTimeout(() => void drain(), 350); }, [drain]);
    const fail = useCallback((message: string) => { setError(message); setReady(false); }, []);
    const finish = useCallback(() => setReady(true), []);
    async function turn(direction: 'next' | 'previous') { if (!engine.current || turning || !ready)
        return; setTurning(true); try {
        await engine.current[direction]();
    }
    catch {
        setError('This page could not be opened. Please reopen the book.');
    }
    finally {
        setTurning(false);
    } }
    async function go(target: string | number) { try {
        await engine.current?.go(target);
        setPanel(null);
    }
    catch {
        setError('That reading position could not be opened.');
    } }
    async function back() { clearTimeout(timer.current); await drain(); if (pending.current)
        return; window.location.assign('/reader'); }
    async function switchFormat(next: 'pdf' | 'epub') { clearTimeout(timer.current); await drain(); setFormat(next); setReady(false); setError(''); setPanel(null); }
    useEffect(() => { const escape = (e: KeyboardEvent) => { if (e.key === 'Escape')
        setPanel(null); }; window.addEventListener('keydown', escape); return () => window.removeEventListener('keydown', escape); }, []);
    const url = `/api/v1/reading/books/${id}/content?format=${format}`;
    const engineProps = { url, initial: position, appearance, onPosition: relocate, onChapters: setChapters, onError: fail, onReady: finish, pdfPages: entry.book.pageCount };
    return <div ref={root} className={`reading-room reading-theme-${appearance.theme}`} data-format={format}>
 <header className="book-toolbar"><div className="toolbar-side"><button className="book-back" onClick={() => void back()} aria-label="Back to library"><Icon name="back"/><span>Library</span></button></div><div className="book-toolbar-title"><span>{entry.book.title}</span><small>{entry.book.author}</small></div><div className="toolbar-side toolbar-end"><button aria-label="Table of contents" title="Table of contents" aria-expanded={panel === 'contents'} aria-controls="book-contents" className={panel === 'contents' ? 'selected' : ''} onClick={() => setPanel(panel === 'contents' ? null : 'contents')}><Icon name="contents"/></button><button className="type-button" aria-label="Reading appearance" title="Reading appearance" aria-expanded={panel === 'appearance'} aria-controls="book-appearance" onClick={() => setPanel(panel === 'appearance' ? null : 'appearance')}>aA</button><button className="fullscreen-button" aria-label="Toggle full screen" onClick={() => { if (document.fullscreenElement)
        void document.exitFullscreen();
    else
        void root.current?.requestFullscreen?.(); }}><Icon name="expand"/></button></div></header>
 {panel && <button className="book-panel-dismiss" aria-label="Close reading panel" onClick={() => setPanel(null)}/>}
 {panel === 'contents' && <aside id="book-contents" className="book-panel contents-panel" role="dialog" aria-label="Table of contents"><div className="panel-heading"><h2>Contents</h2><button aria-label="Close contents" onClick={() => setPanel(null)}><Icon name="close"/></button></div><p className="contents-book-title">{entry.book.title}</p>{format === 'epub' ? <nav aria-label="Chapters">{chapters.map((chapter, i) => <button key={`${chapter.href}-${i}`} style={{ paddingLeft: 20 + chapter.depth * 16 }} onClick={() => void go(chapter.href)}>{chapter.label}</button>)}{chapters.length === 0 && <p>Loading chapters…</p>}</nav> : <><p>This PDF keeps its original page layout.</p><form onSubmit={e => { e.preventDefault(); const page = Number(new FormData(e.currentTarget).get('page')); void go(entry.book.pageCount > 1 ? (page - 1) / (entry.book.pageCount - 1) : 0); }}><label>Go to page<input name="page" type="number" min={1} max={entry.book.pageCount} defaultValue={position.page} required/></label><button className="book-primary" disabled={!ready}>Go to page</button></form></>}</aside>}
 {panel === 'appearance' && <aside id="book-appearance" className="book-panel appearance-panel" role="dialog" aria-label="Reading appearance"><div className="panel-heading"><h2>Reading appearance</h2><button aria-label="Close appearance" onClick={() => setPanel(null)}><Icon name="close"/></button></div>{format === 'epub' ? <><div className="font-size-control"><button aria-label="Decrease text size" disabled={appearance.size <= 16} onClick={() => changeAppearance({ ...appearance, size: appearance.size - 1 })}>A</button><span>{appearance.size} px</span><button aria-label="Increase text size" disabled={appearance.size >= 30} onClick={() => changeAppearance({ ...appearance, size: appearance.size + 1 })}>A</button></div><div className="font-choice" aria-label="Typeface">{(['serif', 'sans'] as const).map(font => <button key={font} aria-pressed={appearance.font === font} style={{ fontFamily: font === 'serif' ? 'Georgia,serif' : 'system-ui,sans-serif' }} onClick={() => changeAppearance({ ...appearance, font })}>{font === 'serif' ? 'Serif' : 'Sans serif'}</button>)}</div><label className="appearance-slider">Line spacing<input type="range" min="1.4" max="2" step="0.1" value={appearance.lineHeight} onChange={e => changeAppearance({ ...appearance, lineHeight: Number(e.target.value) })}/></label></> : <><label className="appearance-slider">Page zoom <span>{Math.round(appearance.zoom * 100)}%</span><input aria-label="PDF page zoom" type="range" min="0.75" max="2" step="0.05" value={appearance.zoom} onChange={e => changeAppearance({ ...appearance, zoom: Number(e.target.value) })}/></label><p className="panel-note">PDF typography and page colours stay as published.</p></>}<div className="theme-choice" aria-label="Reading theme">{(['paper', 'sepia', 'dark'] as const).map(theme => <button key={theme} className={`theme-swatch swatch-${theme}`} aria-label={`${theme} theme`} aria-pressed={appearance.theme === theme} onClick={() => changeAppearance({ ...appearance, theme })}>Aa<span>{theme === 'paper' ? 'Light' : theme === 'sepia' ? 'Sepia' : 'Dark'}</span></button>)}</div>{entry.book.formats.length > 1 && <label className="format-choice">Book format<select aria-label="Book format" value={format} onChange={e => void switchFormat(e.target.value as 'epub' | 'pdf')}>{entry.book.formats.map(f => <option key={f} value={f}>{f === 'epub' ? 'EPUB · reflowable' : 'PDF · original pages'}</option>)}</select></label>}</aside>}
 <main className="book-reading-area" aria-label={`Reading ${entry.book.title}`}><button className="page-arrow page-arrow-left" aria-label="Previous page" disabled={!ready || turning || position.atStart} onClick={() => void turn('previous')}><Icon name="left"/></button><div className={`book-pages ${format === 'pdf' ? 'book-pages-pdf' : ''}`}><div className="book-page-running-title" aria-hidden="true">{entry.book.title}</div><div className="book-engine-wrap">{format === 'epub' ? <EpubEngine key={url} ref={engine} {...engineProps}/> : <PdfEngine key={url} ref={engine} {...engineProps}/>}</div>{!ready && !error && <div className="book-opening" role="status"><span className="book-opening-mark">W</span>Opening your {format.toUpperCase()} edition…</div>}{error && <div className="book-opening"><h2>Let’s reopen this book</h2><p role="alert">{error}</p><button className="book-primary" onClick={reload}>Reopen book</button></div>}</div><button className="page-arrow page-arrow-right" aria-label="Next page" disabled={!ready || turning || position.atEnd} onClick={() => void turn('next')}><Icon name="right"/></button></main>
 <footer className="book-bottom-bar"><div className="book-location"><span>{position.chapter || entry.book.editionLabel}</span><span>{position.label || 'Finding your place…'}</span></div><div className="book-progress-control"><span>{Math.round(scrub / 100)}%</span><input aria-label="Reading progress" type="range" min="0" max="10000" step="1" value={scrub} disabled={!ready} onChange={e => setScrub(Number(e.target.value))} onPointerUp={e => void go(Number(e.currentTarget.value) / 10000)} onKeyUp={e => { if (['ArrowLeft', 'ArrowRight', 'Home', 'End', 'PageUp', 'PageDown'].includes(e.key))
        void go(Number(e.currentTarget.value) / 10000); }}/><span>{position.atEnd ? 'Finished' : format.toUpperCase()}</span></div><div className="book-save-status" role="status">{saveStatus}{saveError && <> · <span>{saveError}</span> <button onClick={() => conflicted.current ? reload() : void drain()}>{conflicted.current ? 'Reload' : 'Retry save'}</button><a href="/reader">Return to library</a></>}</div></footer>
 </div>;
}
