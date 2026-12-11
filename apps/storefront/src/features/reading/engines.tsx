'use client';
import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react';
import type Book from 'epubjs/types/book';
import type Rendition from 'epubjs/types/rendition';
import type { Location as EpubLocation } from 'epubjs/types/rendition';
import type Contents from 'epubjs/types/contents';
import type { PDFDocumentProxy, RenderTask } from 'pdfjs-dist';
export type Appearance = {
    theme: 'paper' | 'sepia' | 'dark';
    font: 'serif' | 'sans';
    size: number;
    lineHeight: number;
    zoom: number;
};
export type ReadingPosition = {
    format: 'epub' | 'pdf';
    location: string;
    progression: number;
    page: number;
    label: string;
    chapter: string;
    atStart: boolean;
    atEnd: boolean;
};
export type Chapter = {
    label: string;
    href: string;
    depth: number;
};
export type Engine = {
    next: () => Promise<void>;
    previous: () => Promise<void>;
    go: (target: string | number) => Promise<void>;
};
type Props = {
    url: string;
    initial: {
        location: string;
        page: number;
        progression: number;
        format: string;
    };
    appearance: Appearance;
    onPosition: (position: ReadingPosition) => void;
    onChapters: (chapters: Chapter[]) => void;
    onError: (message: string) => void;
    onReady: () => void;
    pdfPages: number;
};
const palette = { paper: { background: '#fbfaf6', color: '#272725' }, sepia: { background: '#f3e7d0', color: '#473b2e' }, dark: { background: '#242423', color: '#e0ddd5' } };
const families = { serif: 'Georgia, "Times New Roman", serif', sans: '-apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif' };
function applyAppearance(r: Rendition, a: Appearance) { const colors = palette[a.theme]; r.themes.default({ 'body': { 'background': colors.background, 'color': colors.color, 'padding': '18px 34px !important' }, 'p,li,blockquote': { 'line-height': `${a.lineHeight} !important` }, 'h1,h2,h3': { 'font-family': 'inherit !important', 'line-height': '1.3 !important', 'color': 'inherit !important' }, 'img': { 'max-width': '100% !important', 'max-height': '80vh !important' }, 'a': { 'color': 'inherit' } }); r.themes.font(families[a.font]); r.themes.fontSize(`${a.size}px`); r.themes.override('color', colors.color, true); r.themes.override('background', colors.background, true); }
function keyboard(event: KeyboardEvent, engine: Engine) { if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey)
    return; const target = event.target as HTMLElement | null; if (target?.closest('input,textarea,select,[contenteditable=true]'))
    return; if (event.key === 'ArrowRight') {
    event.preventDefault();
    void engine.next();
} if (event.key === 'ArrowLeft') {
    event.preventDefault();
    void engine.previous();
} }
export const EpubEngine = forwardRef<Engine, Props>(function EpubEngine(props, ref) {
    const host = useRef<HTMLDivElement>(null), bookRef = useRef<Book | null>(null), rendition = useRef<Rendition | null>(null), latest = useRef(props), last = useRef<EpubLocation | null>(null);
    latest.current = props;
    const [ready, setReady] = useState(false);
    const actions = useRef<Engine>({ next: async () => { await rendition.current?.next(); }, previous: async () => { await rendition.current?.prev(); }, go: async (target) => { const b = bookRef.current; const r = rendition.current; if (!b || !r)
            return; await r.display(typeof target === 'number' ? b.locations.cfiFromPercentage(Math.max(0, Math.min(1, target))) : target); } });
    useImperativeHandle(ref, () => actions.current, []);
    useEffect(() => {
        let disposed = false;
        let b: Book | undefined;
        let r: Rendition | undefined;
        let observer: ResizeObserver | undefined; let resizeTimer:ReturnType<typeof setTimeout>|undefined;
        const abort = new AbortController();
        let locationsReady = false;
        const report = (location: EpubLocation) => { last.current = location; if (!locationsReady || disposed)
            return; const percentage = Math.max(0, Math.min(1, b!.locations.percentageFromCfi(location.start.cfi) || 0)); const nav = b!.navigation.get(location.start.href); latest.current.onPosition({ format: 'epub', location: location.start.cfi, progression: Math.round(percentage * 10000), page: Math.max(1, Math.min(props.pdfPages, Math.round(percentage * (props.pdfPages - 1)) + 1)), label: `Page ${location.start.displayed.page} of ${location.start.displayed.total} in chapter`, chapter: nav?.label?.trim() || 'Reading', atStart: location.atStart, atEnd: location.atEnd }); };
        const setup=(async () => {
            try {
                const response = await fetch(props.url, { credentials: 'same-origin', cache: 'no-store', signal: abort.signal });
                if (!response.ok)
                    throw new Error(response.status === 401 ? 'Your session expired. Sign in to continue.' : 'This EPUB is currently unavailable.');
                const bytes = await response.arrayBuffer();
                if (disposed)
                    return;
                const module = await import('epubjs');
                b = new module.Book();
                bookRef.current = b;
                await b.open(bytes, 'binary');
                await b.ready;
                if (disposed) return;
                const navigation = await b.loaded.navigation;
                const flatten = (items: typeof navigation.toc, depth = 0): Chapter[] => items.flatMap(item => [{ label: item.label.trim(), href: item.href, depth }, ...flatten(item.subitems ?? [], depth + 1)]);
                latest.current.onChapters(flatten(navigation.toc));
                r = b.renderTo(host.current!, { width: host.current!.clientWidth, height: host.current!.clientHeight, flow: 'paginated', layout: 'reflowable', spread: 'auto', minSpreadWidth: 1000, allowScriptedContent: false });
                rendition.current = r;
                applyAppearance(r, latest.current.appearance);
                r.hooks.content.register((contents: Contents) => { const meta = contents.document.createElement('meta'); meta.httpEquiv = 'Content-Security-Policy'; meta.content = "default-src 'none'; img-src blob: data:; font-src blob: data:; style-src 'unsafe-inline' blob:; script-src 'none'; connect-src 'none'; form-action 'none'; base-uri 'none'"; contents.document.head.prepend(meta); contents.document.addEventListener('keydown', event => keyboard(event, actions.current)); contents.document.addEventListener('click', event => { const anchor = (event.target as Element).closest?.('a'); if (anchor && /^(https?:|mailto:|javascript:)/i.test(anchor.getAttribute('href') ?? '')) {
                    event.preventDefault();
                    event.stopImmediatePropagation();
                } }, true); });
                r.on('relocated', report);
                try {
                    await r.display(props.initial.format === 'epub' && props.initial.location ? props.initial.location : undefined);
                }
                catch {
                    await r.display();
                }
                if (disposed)
                    return;
                setReady(true);
                latest.current.onReady();
                let previousWidth=host.current!.clientWidth,previousHeight=host.current!.clientHeight;
 observer=new ResizeObserver(()=>{if(disposed||!host.current||!r)return;const width=host.current.clientWidth,height=host.current.clientHeight;if(width===previousWidth&&height===previousHeight)return;previousWidth=width;previousHeight=height;const cfi=last.current?.start.cfi;r.resize(width,height);clearTimeout(resizeTimer);resizeTimer=setTimeout(()=>{if(!disposed&&cfi)void r!.display(cfi).catch(()=>{});},180);});
                observer.observe(host.current!);
                await b.locations.generate(1200);
                if (disposed)
                    return;
                locationsReady = true;
                if (last.current)
                    report(last.current);
            }
            catch (error) {
                if (!disposed)
                    latest.current.onError(error instanceof Error ? error.message : 'The EPUB could not be opened.');
            }
        })();
        const key = (event: KeyboardEvent) => keyboard(event, actions.current);
        window.addEventListener('keydown', key);
        return () => { disposed = true; abort.abort(); observer?.disconnect(); clearTimeout(resizeTimer); window.removeEventListener('keydown', key);
 void setup.then(async()=>{if(r){r.q.clear();await r.q.run();r.q.stop();}b?.destroy();}).catch(()=>{});
 rendition.current = null; bookRef.current = null; };
    }, [props.url]);
    useEffect(() => { const r = rendition.current; if (!ready || !r)
        return; const cfi = last.current?.start.cfi; applyAppearance(r, props.appearance); const timer = setTimeout(() => { if (cfi)
        void r.display(cfi).catch(() => { }); }, 100); return () => clearTimeout(timer); }, [props.appearance, ready]);
    return <div ref={host} className="epub-surface" data-testid="epub-surface" aria-label="Reflowable book pages"/>;
});
export const PdfEngine = forwardRef<Engine, Props>(function PdfEngine(props, ref) {
    const host = useRef<HTMLDivElement>(null), canvas = useRef<HTMLCanvasElement>(null), doc = useRef<PDFDocumentProxy | null>(null), latest = useRef(props), render = useRef<RenderTask | null>(null);
    latest.current = props;
    const [number, setNumber] = useState(props.initial.page), [size, setSize] = useState({ width: 0, height: 0 }), [loaded, setLoaded] = useState(false), [text, setText] = useState('');
    const numberRef = useRef(number);
    numberRef.current = number;
    const actions = useRef<Engine>({ next: async () => setNumber(n => Math.min(doc.current?.numPages ?? n, n + 1)), previous: async () => setNumber(n => Math.max(1, n - 1)), go: async (target) => { if (typeof target === 'number')
            setNumber(Math.max(1, Math.min(doc.current?.numPages ?? 1, Math.round(target * ((doc.current?.numPages ?? 1) - 1)) + 1))); } });
    useImperativeHandle(ref, () => actions.current, []);
    useEffect(() => { let disposed = false; let document: PDFDocumentProxy | undefined; let task: ReturnType<typeof import('pdfjs-dist').getDocument> | undefined; const abort = new AbortController(); void (async () => { try {
        const module = await import('pdfjs-dist');
        module.GlobalWorkerOptions.workerSrc = '/reader-assets/pdfjs/pdf.worker.min.mjs';
        const response = await fetch(props.url, { credentials: 'same-origin', cache: 'no-store', signal: abort.signal });
        if (!response.ok)
            throw new Error('This PDF is currently unavailable.');
        const bytes = await response.arrayBuffer();
        if (disposed)
            return;
        task = module.getDocument({ data: bytes, cMapUrl: '/reader-assets/pdfjs/cmaps/', cMapPacked: true, standardFontDataUrl: '/reader-assets/pdfjs/standard_fonts/', wasmUrl: '/reader-assets/pdfjs/wasm/' });
        document = await task.promise;
        if (disposed) {
            await task.destroy();
            return;
        }
        doc.current = document;
        setNumber(n => Math.max(1, Math.min(document!.numPages, n)));
        setLoaded(true);
        latest.current.onChapters([]);
        latest.current.onReady();
    }
    catch (error) {
        if (!disposed)
            latest.current.onError(error instanceof Error ? error.message : 'The PDF could not be opened.');
    } })(); return () => { disposed = true; abort.abort(); render.current?.cancel(); void task?.destroy(); doc.current = null; }; }, [props.url]);
    useEffect(() => { if (!host.current)
        return; const observer = new ResizeObserver(entries => { const box = entries[0].contentRect; setSize({ width: box.width, height: box.height }); }); observer.observe(host.current); return () => observer.disconnect(); }, []);
    useEffect(() => { if (!loaded || !doc.current || !canvas.current || !size.width)
        return; let disposed = false; render.current?.cancel(); void (async () => { try {
        const pdfPage = await doc.current!.getPage(number);
        if (disposed)
            return;
        const natural = pdfPage.getViewport({ scale: 1 });
        const scale = Math.max(.2, Math.min((size.width - 48) / natural.width, (size.height - 36) / natural.height)) * props.appearance.zoom;
        const viewport = pdfPage.getViewport({ scale });
        const ratio = Math.min(window.devicePixelRatio || 1, 2);
        const el = canvas.current!;
        el.width = Math.ceil(viewport.width * ratio);
        el.height = Math.ceil(viewport.height * ratio);
        el.style.width = `${viewport.width}px`;
        el.style.height = `${viewport.height}px`;
        const task = pdfPage.render({ canvas: el, viewport, transform: ratio === 1 ? undefined : [ratio, 0, 0, ratio, 0, 0] });
        render.current = task;
        await task.promise;
        const content = await pdfPage.getTextContent();
        if (disposed)
            return;
        setText(content.items.map(item => 'str' in item ? item.str : '').join(' '));
        const total = doc.current!.numPages;
        latest.current.onPosition({ format: 'pdf', location: '', progression: total > 1 ? Math.round((number - 1) / (total - 1) * 10000) : 0, page: number, label: `Page ${number} of ${total}`, chapter: latest.current.pdfPages === 1 ? 'Single-page document' : 'PDF edition', atStart: number === 1, atEnd: number === total });
    }
    catch (error) {
        if (!disposed && !(error instanceof Error && error.name === 'RenderingCancelledException'))
            latest.current.onError('This page could not be rendered. Reopen the book to retry.');
    } })(); return () => { disposed = true; render.current?.cancel(); }; }, [number, size, loaded, props.appearance.zoom]);
    useEffect(() => { const key = (event: KeyboardEvent) => keyboard(event, actions.current); window.addEventListener('keydown', key); return () => window.removeEventListener('keydown', key); }, []);
    return <div ref={host} className="pdf-surface" data-testid="pdf-surface"><canvas ref={canvas} width={0} height={0} aria-label={`Book page ${number}`} role="img"/><div className="sr-only" aria-live="polite">{text}</div></div>;
});
