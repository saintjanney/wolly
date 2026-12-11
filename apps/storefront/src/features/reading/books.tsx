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
    return <><div className="reader-page-heading"><p className="eyebrow">{store ? 'Find your next chapter' : 'Your stories, your pace'}</p><h1>{store ? 'Store' : 'My library'}</h1><p>{store ? 'Discover free ebooks and audiobooks, approved and published by Wolly creators.' : 'Pick up where you left off, or find something new.'}</p></div>{error && <p role="alert">{error} <button onClick={() => void load()}>Retry</button></p>}{notice && <p role="status">{notice}</p>}<label className="book-search">Search by title, author or language<input type="search" value={search} onChange={e => setSearch(e.target.value)}/></label>{!loaded && !error && <p role="status">Loading your books…</p>}{loaded && filtered.length === 0 && <section className="library-welcome"><h2>{search ? 'No matching books' : store ? 'The first shelves are on their way' : 'Your next chapter starts here'}</h2><p>{store ? 'Approved free ebooks and audiobooks will appear here as creators publish them.' : 'Explore the Store and add a free ebook to begin reading.'}</p>{!store && <Link className="primary-link" href="/reader/store">Explore the Store ↗</Link>}</section>}
 <div className="book-grid">{filtered.map(b => { const entry = library.find(e => e.book.deliveryId === b.deliveryId); return <article className="book-card" key={b.deliveryId}>{b.available && <img src={`/api/v1/reading/books/${b.deliveryId}/cover`} alt={`Cover of ${b.title}`}/>}<div><p className="eyebrow">{b.contentType==='audiobook'?'Audiobook':'Ebook'} · {b.language} · {b.genre||b.category.replace('_', ' ')}</p><h2>{b.title}</h2><p>By {b.author}</p><p className="book-description">{b.description}</p><p>{b.editionLabel}{b.seriesName ? ` · ${b.seriesName} #${b.seriesPosition}` : ''}</p><p>{b.contentType==='audiobook'?`${Math.ceil((b.durationSeconds??0)/60)} minutes`:`${b.pageCount} pages`} · Free</p>{!b.available ? <p>This title is currently unavailable.</p> : entry ? <><Link className="primary-link" href={`/reader/books/${b.deliveryId}`}>{entry.progress.version > 0 && entry.progress.publicationId === b.publicationId ? (entry.progress.format==='audio'?`Continue · ${Math.floor((entry.progress.positionSeconds??0)/60)} min`:entry.progress.format==='epub'?`Continue · ${Math.round(entry.progress.progression/100)}%`:`Continue · page ${entry.progress.page}`) : b.contentType==='audiobook'?'Listen now':'Read now'} ↗</Link></> : <button disabled={busy === b.deliveryId} onClick={() => void add(b.deliveryId)}>{busy === b.deliveryId ? 'Adding…' : 'Add to library · Free'}</button>}</div></article>; })}</div></>;
}
export {ReadBook} from './reading-room';
