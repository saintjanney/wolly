'use client';
import { useEffect, useRef, useState } from 'react';
import { createPublishingClient, type ReaderEntry } from '@wolly/api-client';
const api = createPublishingClient();
function clock(seconds: number) { return `${Math.floor(seconds / 60)}:${String(Math.floor(seconds % 60)).padStart(2, '0')}`; }
export function AudioRoom({ id, entry, reload }: {
    id: string;
    entry: ReaderEntry;
    reload: () => void;
}) {
    const audio = useRef<HTMLAudioElement>(null), version = useRef(entry.progress.version), pending = useRef<number | null>(null), flight = useRef<Promise<void> | null>(null), conflict = useRef(false), last = useRef(entry.progress.positionSeconds ?? 0), restored = useRef(false);
    const [position, setPosition] = useState(last.current), [status, setStatus] = useState('Your place is saved'), [error, setError] = useState(''), [rate, setRate] = useState('1');
    async function save() { if (flight.current)
        return flight.current; if (conflict.current)
        return; const task = (async () => { while (pending.current !== null) {
        const seconds = pending.current;
        pending.current = null;
        try {
            setStatus('Saving your place…');
            const p = await api.saveProgress(id, { publicationId: entry.book.publicationId, version: version.current, page: 1, format: 'audio', location: '', progression: 0, positionSeconds: seconds });
            version.current = p.version;
            last.current = seconds;
            setStatus('Your place is saved');
            setError('');
        }
        catch (e) {
            pending.current = pending.current ?? seconds;
            conflict.current = true;
            setError(e instanceof Error ? e.message : 'Unable to save your place.');
            setStatus('Place not saved');
            break;
        }
    } })(); flight.current = task; try {
        await task;
    }
    finally {
        flight.current = null;
    } }
    function queue() { const el = audio.current; if (!el || !restored.current)
        return; const n = Math.max(0, Math.min(entry.book.durationSeconds ?? 0, Math.floor(el.currentTime))); setPosition(n); if (n !== last.current) {
        pending.current = n;
        void save();
    } }
    useEffect(() => { const timer = setInterval(queue, 5000); const el = audio.current; function hide() { if (document.visibilityState === 'hidden')
        queue(); } document.addEventListener('visibilitychange', hide); return () => { clearInterval(timer); document.removeEventListener('visibilitychange', hide); if (el && restored.current) {
        pending.current = Math.min(entry.book.durationSeconds ?? 0, Math.floor(el.currentTime));
        void save();
    } }; }, [id]);
    return <div className="audio-room"><header><a href="/reader" onClick={queue}>← Library</a><span>Audiobook · {entry.book.language}</span></header><main><img src={`/api/v1/reading/books/${id}/cover`} alt={`Cover of ${entry.book.title}`}/><h1>{entry.book.title}</h1><p>By {entry.book.author}</p><p>{entry.book.description}</p><audio ref={audio} controls preload="metadata" src={`/api/v1/reading/books/${id}/content?format=audio`} onLoadedMetadata={() => { const el = audio.current; if (el && !restored.current) {
        el.currentTime = last.current;
        restored.current = true;
    } }} onPause={queue} onSeeked={queue} onEnded={queue} onTimeUpdate={() => { if (audio.current)
        setPosition(Math.floor(audio.current.currentTime)); }} onError={() => setError('Unable to load this recording. Reopen it to check availability.')}/><p>{clock(position)} / {clock(entry.book.durationSeconds ?? 0)}</p><label>Playback speed<select value={rate} onChange={e => { setRate(e.target.value); if (audio.current)
        audio.current.playbackRate = Number(e.target.value); }}>{['0.75', '1', '1.25', '1.5', '1.75', '2'].map(v => <option key={v} value={v}>{v}×</option>)}</select></label><p className="book-save-status" role="status">{status}</p>{error && <p role="alert">{error} <button onClick={reload}>Reopen audiobook</button></p>}</main></div>;
}
