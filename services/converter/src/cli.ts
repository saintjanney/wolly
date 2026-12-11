/** Private bounded worker protocol. Never exposed as an HTTP conversion endpoint. */
import { PDFDocument, PDFName, PDFDict, PDFArray } from 'pdf-lib';
import JSZip from 'jszip';
import { XMLParser, XMLValidator } from 'fast-xml-parser';
import path from 'node:path';
import {importAudio} from './audio';
import { convertManuscript } from './convert';
import { sanitizeHtml, toPlainText } from './book-html';
import { buildPdf } from './pdf';
import {buildEpub} from './epub';
import { mintProvenance } from './provenance';
import type { BookImage } from './ingest';
import type { Chapter } from './epub';
type RecordValue = Record<string, unknown>;
function record(v: unknown): RecordValue { if (!v || typeof v !== 'object')
    throw new Error('Invalid EPUB structure.'); return v as RecordValue; }
function list(v: unknown): unknown[] { return v === undefined ? [] : Array.isArray(v) ? v : [v]; }
function xml(text: string): RecordValue { text = text.replace(/<!DOCTYPE\s+html(?:\s+(?:PUBLIC|SYSTEM)\s+[^<>[\]]+)?\s*>/i, ''); if (text.length > 3 * 1024 * 1024 || /<!DOCTYPE|<!ENTITY/i.test(text) || XMLValidator.validate(text) !== true)
    throw new Error('Invalid or unsupported EPUB XML.'); return record(new XMLParser({ ignoreAttributes: false, removeNSPrefix: true, processEntities: false }).parse(text)); }
function local(base: string, href: string): string { if (/[?#\\]/.test(href) || /^[a-z]+:/i.test(href) || href.startsWith('/'))
    throw new Error('EPUB resources must be local files.'); const result = path.posix.normalize(path.posix.join(base, decodeURIComponent(href))); if (result.startsWith('../') || result === '..')
    throw new Error('Unsafe EPUB resource path.'); return result; }
async function importEpub(data: Buffer, request: Request) {
    const zip = await JSZip.loadAsync(data, { checkCRC32: true });
    const files = Object.values(zip.files);
    if (files.length > 1000)
        throw new Error('Too many EPUB files.');
    let expanded = 0;
    for (const f of files) {
        const size = (f as unknown as {
            _data?: {
                uncompressedSize: number;
            };
        })._data?.uncompressedSize ?? 0;
        expanded += size;
        if (size > 30 * 1024 * 1024 || expanded > 100 * 1024 * 1024 || f.name !== f.unsafeOriginalName && f.unsafeOriginalName !== undefined)
            throw new Error('Unsafe or oversized EPUB archive.');
    }
    async function read(name: string) { const f = zip.file(name); if (!f)
        throw new Error('EPUB resource is missing.'); return f.async('string'); }
    if (await read('mimetype') !== 'application/epub+zip' || zip.file('META-INF/encryption.xml'))
        throw new Error('Only DRM-free EPUBs are supported.');
    const container = record(xml(await read('META-INF/container.xml')).container);
    const roots = record(container.rootfiles);
    const root = record(list(roots.rootfile)[0]);
    const opf = local('', String(root['@_full-path'] ?? ''));
    const pkg = record(xml(await read(opf)).package);
    const manifest = new Map<string, RecordValue>();
    for (const value of list(record(pkg.manifest).item)) {
        const item = record(value);
        manifest.set(String(item['@_id']), item);
    }
    const spine = list(record(pkg.spine).itemref);
    if (spine.length === 0 || spine.length > 500)
        throw new Error('The EPUB has no supported reading order.');
    const images: BookImage[] = [];
    const imageMap = new Map<string, string>();
    for (const item of manifest.values()) {
        const mime = String(item['@_media-type']);
        if (!['image/png', 'image/jpeg', 'image/gif', 'image/webp'].includes(mime))
            continue;
        const name = local(path.posix.dirname(opf), String(item['@_href']));
        const file = zip.file(name);
        if (!file)
            throw new Error('EPUB image is missing.');
        const bytes = await file.async('nodebuffer');
        if (bytes.length > 10 * 1024 * 1024)
            throw new Error('EPUB image is too large.');
        const ext = mime === 'image/jpeg' ? 'jpg' : mime.split('/')[1];
        const imagePath = `images/img-${images.length + 1}.${ext}`;
        images.push({ path: imagePath, contentType: mime, data: bytes });
        imageMap.set(name, imagePath);
    }
    const chapters: Chapter[] = [];
    for (const value of spine) {
        const ref = record(value);
        const item = manifest.get(String(ref['@_idref']));
        if (!item || item['@_media-type'] !== 'application/xhtml+xml')
            throw new Error('EPUB reading order must contain XHTML chapters.');
        const name = local(path.posix.dirname(opf), String(item['@_href']));
        let html = await read(name);
        xml(html);
        const body = html.match(/<body(?:\s[^>]*)?>([\s\S]*?)<\/body\s*>/i);
        if (!body)
            throw new Error('EPUB chapter is missing its body.');
        html = body[1];
        html = html.replace(/<img\b[^>]*>/gi, tag => tag.replace(/\bsrc\s*=\s*(["'])(.*?)\1/i, (_, quote: string, src: string) => { let replacement = ''; try {
            replacement = imageMap.get(local(path.posix.dirname(name), src)) ?? '';
        }
        catch { /* Remote resources are omitted. */ } return `src=${quote}${replacement}${quote}`; }));
        const nodes = sanitizeHtml(html);
        const heading=nodes.find(n=>['h1','h2','h3'].includes(n.tag));
 chapters.push({ title: heading?toPlainText([heading]):`Chapter ${chapters.length + 1}`, nodes });
    }
    const text = chapters.map(c => toPlainText(c.nodes.filter((n): n is Exclude<typeof n, string> => typeof n !== 'string'))).join(' ');
    if (!text.trim())
        throw new Error('The EPUB has no readable text. Fixed-layout or image-only EPUBs need a PDF upload.');
    const provenance=mintProvenance({bookId:request.bookId,title:request.title,author:request.author});
 const [pressed,epub]=await Promise.all([buildPdf({title:request.title,author:request.author,chapters,images,provenance}),buildEpub({title:request.title,author:request.author,language:request.language||'en',description:request.description,chapters,images,cover:null,provenance})]);
    return { pdf: pressed.pdf, epub, report: { pageCount: pressed.pageCount, wordCount: text.trim().split(/\s+/).length, chapterCount: chapters.length, sourceFormat: 'epub', warnings: ['EPUB imported in spine order into safe reflowable EPUB and PDF editions. Original typography, CSS, interactive elements and unsupported images may differ. Review the entire preview before submitting. The original EPUB is preserved privately.'] } };
}
async function importPdf(data: Buffer) {
    const pdf = await PDFDocument.load(data, { ignoreEncryption: false, throwOnInvalidObject: true });
    if (pdf.getPageCount() < 1 || pdf.getPageCount() > 500)
        throw new Error('PDFs must have between 1 and 500 pages.');
    const forbidden = new Set(['JS', 'JavaScript', 'AA', 'OpenAction', 'Launch', 'EmbeddedFiles', 'XFA', 'AcroForm', 'RichMedia', 'Encrypt', 'SubmitForm', 'ImportData']);
    for (const [, obj] of pdf.context.enumerateIndirectObjects()) {
        const inspect = (value: unknown, depth: number): void => { if (depth > 40)
            throw new Error('PDF structure is too deeply nested.'); if (value instanceof PDFDict) {
            for (const [key, v] of value.entries()) {
                if (forbidden.has(key.decodeText()))
                    throw new Error('Upload a flattened, unencrypted PDF without forms, scripts or embedded files.');
                if (key.decodeText() === 'S' && v instanceof PDFName && forbidden.has(v.decodeText()))
                    throw new Error('Active PDF actions are not supported.');
                inspect(v, depth + 1);
            }
        }
        else if (value instanceof PDFArray) {
            for (const v of value.asArray())
                inspect(v, depth + 1);
        } };
        inspect(obj, 0);
    }
    const clean = await PDFDocument.create();
    for (const page of await clean.copyPages(pdf, pdf.getPageIndices())) {
        page.node.delete(PDFName.of('Annots'));
        clean.addPage(page);
    }
    return { pdf: Buffer.from(await clean.save()), epub: Buffer.alloc(0), report: { pageCount: clean.getPageCount(), wordCount: 0, chapterCount: 0, sourceFormat: 'pdf', warnings: ['PDF page layout is preserved. Interactive annotations and links are removed. EPUB is not generated from PDF. Review accessibility and all pages before submitting.'] } };
}
interface Request {
    contentType?: string;
    bookId: string;
    title: string;
    author: string;
    language: string;
    description: string;
    filename: string;
    data: string;
}
async function main() { const chunks: Buffer[] = []; let size = 0; for await (const chunk of process.stdin) {
    size += chunk.length;
    if (size > 72 * 1024 * 1024)
        throw new Error('Input too large.');
    chunks.push(Buffer.from(chunk));
} const r = JSON.parse(Buffer.concat(chunks).toString('utf8')) as Request; const data = Buffer.from(r.data, 'base64'); if (!data.length || data.length > 50 * 1024 * 1024)
    throw new Error('Manuscripts must be non-empty and at most 50 MiB.'); const ext = path.extname(r.filename).toLowerCase(); let result; if (ext === '.mp3'||ext === '.m4b'){if(r.contentType!=="audiobook")throw new Error('Unexpected audio input.');process.stdout.write(JSON.stringify(await importAudio(data,ext)));return;} if(r.contentType==="audiobook")throw new Error('Expected MP3 or M4B.'); if (ext === '.pdf')
    result = await importPdf(data);
else if (ext === '.epub')
    result = await importEpub(data, r);
else {
    const converted = await convertManuscript({ ...r, manuscriptFileName: r.filename, manuscript: data });
    result = { pdf: converted.pdf, epub: converted.epub, report: { pageCount: converted.pageCount, wordCount: converted.wordCount, chapterCount: converted.chapterCount, sourceFormat: converted.sourceFormat, warnings: [...converted.warnings, ...(converted.unsupportedGlyphs.length ? [`Some characters are not supported by the bundled reading fonts: ${converted.unsupportedGlyphs.join(' ')}. Inspect the preview carefully.`] : [])] } };
} process.stdout.write(JSON.stringify({ ...result, pdf: result.pdf.toString('base64'), epub: result.epub.toString('base64') })); }
main().catch(() => { process.stdout.write(JSON.stringify({ error: 'This file could not be processed safely. Check that it is a valid, unencrypted document within the supported limits, then upload it again.' })); process.exitCode = 0; });
