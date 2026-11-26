'use client';
import Link from 'next/link';
import { useEffect, useState } from 'react';
import { createPublishingClient, type ReaderBook, type ReaderEntry } from '@wolly/api-client';
const api = createPublishingClient();
export function Books({ store = false }: {
    store?: boolean;
}) {
    const [books, setBooks] = useState<ReaderBook[]>([]), [library, setLibrary] = useState<ReaderEntry[]>([]), [loaded, setLoaded] = useState(false), [error, setError] = useState(''), [notice, setNotice] = useState(''), [busy, setBusy] = useState(''), [search, setSearch] = useState('');
    async function load() { setError(''); try {
        const l = await api.library();
        setLibrary(l);
        setBooks(store ? await api.store() : l.map(e => e.book));
        setLoaded(true);
    }
    catch (e) {
        setError(e instanceof Error ? e.message : 'Unable to load books.');
    } }
    useEffect(() => { void load(); }, [store]);
    const filtered = books.filter(b => `${b.title} ${b.author} ${b.language} ${b.category}`.toLowerCase().includes(search.toLowerCase()));
    async function add(id: string) { setBusy(id); setError(''); try {
        await api.addToLibrary(id);
        setLibrary(await api.library());
        setNotice('Added to your library. You can start reading now.');
    }
    catch (e) {
        setError(e instanceof Error ? e.message : 'Please retry.');
    }
    finally {
        setBusy('');
    } }
    return <><div className="reader-page-heading"><p className="eyebrow">{store ? 'Find your next chapter' : 'Your stories, your pace'}</p><h1>{store ? 'Store' : 'My library'}</h1><p>{store ? 'Discover free ebooks, approved and published by Wolly creators.' : 'Pick up where you left off, or find something new.'}</p></div>{error && <p role="alert">{error} <button onClick={() => void load()}>Retry</button></p>}{notice && <p role="status">{notice}</p>}<label className="book-search">Search by title, author or language<input type="search" value={search} onChange={e => setSearch(e.target.value)}/></label>{!loaded && !error && <p role="status">Loading your books…</p>}{loaded && filtered.length === 0 && <section className="library-welcome"><h2>{search ? 'No matching books' : store ? 'The first shelves are on their way' : 'Your next chapter starts here'}</h2><p>{store ? 'Approved free ebooks will appear here as creators publish them.' : 'Explore the Store and add a free ebook to begin reading.'}</p>{!store && <Link className="primary-link" href="/reader/store">Explore the Store ↗</Link>}</section>}
 <div className="book-grid">{filtered.map(b => { const entry = library.find(e => e.book.deliveryId === b.deliveryId); return <article className="book-card" key={b.deliveryId}>{b.available && <img src={`/api/v1/reading/books/${b.deliveryId}/cover`} alt={`Cover of ${b.title}`}/>}<div><p className="eyebrow">{b.language} · {b.category.replace('_', ' ')}</p><h2>{b.title}</h2><p>By {b.author}</p><p className="book-description">{b.description}</p><p>{b.editionLabel}{b.seriesName ? ` · ${b.seriesName} #${b.seriesPosition}` : ''}</p><p>{b.pageCount} pages · Free</p>{!b.available ? <p>This title is currently unavailable.</p> : entry ? <><Link className="primary-link" href={`/reader/books/${b.deliveryId}`}>{entry.progress.version > 0 && entry.progress.publicationId === b.publicationId ? `Continue · page ${entry.progress.page}` : 'Read now'} ↗</Link></> : <button disabled={busy === b.deliveryId} onClick={() => void add(b.deliveryId)}>{busy === b.deliveryId ? 'Adding…' : 'Add to library · Free'}</button>}</div></article>; })}</div></>;
}
export function ReadBook({ id }: {
    id: string;
}) {
    const [entry, setEntry] = useState<ReaderEntry | null>(null), [page, setPage] = useState(1), [error, setError] = useState(''), [busy, setBusy] = useState(false), [notice, setNotice] = useState('');
    async function load() { setError(''); try {
        const v = await api.book(id);
        setEntry(v);
        setPage(v.progress.page);
    }
    catch (e) {
        setError(e instanceof Error ? e.message : 'Unable to open book.');
    } }
    useEffect(() => { void load(); }, [id]);
    async function save(next: number) { if (!entry)
        return; setBusy(true); setError(''); setNotice(''); try {
        const p = await api.saveProgress(id, { ...entry.progress, page: next });
        setEntry({ ...entry, progress: p });
        setPage(p.page);
        setNotice(`Your place is saved at page ${p.page}.`);
    }
    catch (e) {
        setError(e instanceof Error ? e.message : 'Progress could not be saved.');
    }
    finally {
        setBusy(false);
    } }
    return <><p><Link href="/reader">← My library</Link></p>{error && <p role="alert">{error} <button onClick={() => void load()}>Reload book</button></p>}{!entry && !error && <p role="status">Opening your book…</p>}{entry && <><div className="reader-page-heading"><p className="eyebrow">{entry.book.author} · {entry.book.language}</p><h1>{entry.book.title}</h1><p>{entry.book.editionLabel}</p></div><div className="reading-controls"><button disabled={busy || page <= 1} onClick={() => void save(page - 1)}>Previous page</button><form onSubmit={e => { e.preventDefault(); void save(Number(new FormData(e.currentTarget).get('page'))); }} key={page}><label>Page <input name="page" type="number" min={1} max={entry.book.pageCount} defaultValue={page} required/> of {entry.book.pageCount}</label><button disabled={busy}>Go and save</button></form><button disabled={busy || page >= entry.book.pageCount} onClick={() => void save(page + 1)}>Next page</button></div><p className="reading-note">Use these page controls to save your place. Scrolling inside the PDF does not update your saved page.</p>{notice && <p role="status">{notice}</p>}<iframe key={`${entry.book.publicationId}-${page}`} title={`Reading ${entry.book.title}`} className="reading-frame" src={`/api/v1/reading/books/${id}/content#page=${page}&view=FitH`}/><p><a href={`/api/v1/reading/books/${id}/content#page=${page}`} target="_blank" rel="noreferrer">Open reading file in a new tab ↗</a></p></>}</>;
}
