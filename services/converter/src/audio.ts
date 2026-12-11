/** Validate a local recording and remux only its audio stream. No external inputs. */
import { execFile } from 'node:child_process';
import { promisify } from 'node:util';
import { mkdtemp, writeFile, readFile, rm, stat } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
const run = promisify(execFile);
export async function importAudio(data: Buffer, ext: string) {
    const dir = await mkdtemp(path.join(tmpdir(), 'wolly-audio-'));
    try {
        const source = path.join(dir, `input${ext}`), output = path.join(dir, ext === '.mp3' ? 'book.mp3' : 'book.m4a');
        await writeFile(source, data, { mode: 0o600 });
        const { stdout } = await run('ffprobe', ['-v', 'error', '-protocol_whitelist', 'file,pipe', '-show_streams', '-show_format', '-of', 'json', source], { timeout: 20000, maxBuffer: 1024 * 1024 });
        const probe = JSON.parse(stdout) as {
            format?: {
                duration?: string;
                format_name?: string;
            };
            streams?: {
                codec_type?: string;
                codec_name?: string;
                codec_tag_string?: string;
            }[];
        };
        const streams = probe.streams ?? [], audio = streams.filter(s => s.codec_type === 'audio');
        const duration = Number(probe.format?.duration);
        if (audio.length !== 1 || streams.some(s => s.codec_type !== 'audio' && s.codec_type !== 'video') || !Number.isFinite(duration) || duration <= 0 || duration > 86400 || audio[0].codec_tag_string === 'enca' || (ext === '.mp3' ? audio[0].codec_name !== 'mp3' || probe.format?.format_name !== 'mp3' : audio[0].codec_name !== 'aac' || !probe.format?.format_name?.includes('mp4')))
            throw new Error('Unsupported, encrypted or invalid recording.');
        await run('ffmpeg', ['-nostdin', '-v', 'error', '-protocol_whitelist', 'file,pipe', '-i', source, '-map', '0:a:0', '-c:a', 'copy', '-map_metadata', '-1', '-map_chapters', '-1', '-vn', ...(ext === '.mp3' ? [] : ['-movflags', '+faststart']), output], { timeout: 90000, maxBuffer: 8192 });
        if ((await stat(output)).size > 50 * 1024 * 1024)
            throw new Error('Recording too large.');
        return { pdf: '', epub: '', audio: (await readFile(output)).toString('base64'), audioMime: ext === '.mp3' ? 'audio/mpeg' : 'audio/mp4', report: { pageCount: 0, wordCount: 0, chapterCount: 0, durationSeconds: Math.ceil(duration), sourceFormat: ext.slice(1), warnings: ['Listen to the entire recording before submission. Embedded artwork, metadata and chapter markers are removed; playback is a single audio track.'] } };
    }
    finally {
        await rm(dir, { recursive: true, force: true });
    }
}
