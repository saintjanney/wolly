// Outbound HTTP, with the politeness rules from PRD §6 enforced in one place.
//
//   * descriptive User-Agent carrying a contact URL (M1 confirmed every source
//     returns identical content to this and to a browser UA, so there is no
//     reason to impersonate one)
//   * one request at a time per host, minimum 2 seconds between them
//   * 10 second hard timeout
//   * conditional requests, 304 honoured
//
// Only MyJoyOnline actually emits ETag/Last-Modified, but sending the headers is
// free and correct, and costs nothing when the source ignores them.

export const DEFAULT_USER_AGENT =
  "folio/0.1 (+https://github.com/LuminLLC/folio; daily news digest)";

export interface HttpCacheEntry {
  etag?: string;
  last_modified?: string;
}

/** url -> validators from the previous fetch. Persisted in sources.http_cache. */
export type HttpCache = Record<string, HttpCacheEntry>;

export interface FetchResult {
  url: string;
  status: number;
  /** True when the server answered 304 and body is empty. */
  notModified: boolean;
  body: string;
  cache: HttpCacheEntry;
}

export interface PoliteFetcherOptions {
  userAgent?: string;
  minHostGapMs?: number;
  timeoutMs?: number;
  maxBytes?: number;
}

export class PoliteFetcher {
  private readonly userAgent: string;
  private readonly minHostGapMs: number;
  private readonly timeoutMs: number;
  private readonly maxBytes: number;

  /** Per-host tail of the request chain, so requests to one host serialise. */
  private hostQueue = new Map<string, Promise<unknown>>();

  readonly log: Array<{ url: string; status: number; ms: number }> = [];

  constructor(options: PoliteFetcherOptions = {}) {
    this.userAgent = options.userAgent ?? DEFAULT_USER_AGENT;
    this.minHostGapMs = options.minHostGapMs ?? 2_000;
    this.timeoutMs = options.timeoutMs ?? 10_000;
    this.maxBytes = options.maxBytes ?? 5_000_000;
  }

  /**
   * GET `url`, replaying any cached validators. Requests to the same host are
   * serialised and spaced by `minHostGapMs`; different hosts run concurrently.
   */
  get(url: string, cache: HttpCache = {}, accept?: string): Promise<FetchResult> {
    const host = new URL(url).host;
    const previous = this.hostQueue.get(host) ?? Promise.resolve();

    const result = previous
      .catch(() => {})
      .then(async () => {
        await sleep(this.minHostGapMs);
        return this.request(url, cache[url] ?? {}, accept);
      });

    // Chain the next request for this host behind this one, failures included.
    this.hostQueue.set(host, result.catch(() => {}));
    return result;
  }

  private async request(
    url: string,
    validators: HttpCacheEntry,
    accept?: string,
  ): Promise<FetchResult> {
    const headers: Record<string, string> = {
      "User-Agent": this.userAgent,
      "Accept": accept ?? "*/*",
      "Accept-Language": "en-GB,en;q=0.9",
    };
    if (validators.etag) headers["If-None-Match"] = validators.etag;
    if (validators.last_modified) headers["If-Modified-Since"] = validators.last_modified;

    const startedAt = Date.now();
    let response: Response;
    try {
      response = await fetch(url, {
        headers,
        redirect: "follow",
        signal: AbortSignal.timeout(this.timeoutMs),
      });
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(`GET ${url} failed: ${message}`);
    }

    const cache: HttpCacheEntry = {};
    const etag = response.headers.get("ETag");
    const lastModified = response.headers.get("Last-Modified");
    if (etag) cache.etag = etag;
    if (lastModified) cache.last_modified = lastModified;

    if (response.status === 304) {
      // Nothing to read, but keep the validators we sent so they persist.
      await response.body?.cancel();
      this.log.push({ url, status: 304, ms: Date.now() - startedAt });
      return { url, status: 304, notModified: true, body: "", cache: { ...validators, ...cache } };
    }

    if (!response.ok) {
      await response.body?.cancel();
      this.log.push({ url, status: response.status, ms: Date.now() - startedAt });
      throw new Error(`GET ${url} returned ${response.status}`);
    }

    const body = await readCapped(response, this.maxBytes);
    this.log.push({ url, status: response.status, ms: Date.now() - startedAt });
    return { url, status: response.status, notModified: false, body, cache };
  }
}

/**
 * Read at most `maxBytes`. BFT article pages are ~280 KB and a redesign could
 * make them larger; an unbounded read in the worker is a
 * failure mode waiting to happen.
 */
async function readCapped(response: Response, maxBytes: number): Promise<string> {
  const reader = response.body?.getReader();
  if (!reader) return "";

  const chunks: Uint8Array[] = [];
  let total = 0;
  try {
    while (total < maxBytes) {
      const { done, value } = await reader.read();
      if (done) break;
      if (value) {
        chunks.push(value);
        total += value.byteLength;
      }
    }
  } finally {
    await reader.cancel().catch(() => {});
  }

  const merged = new Uint8Array(Math.min(total, maxBytes));
  let offset = 0;
  for (const chunk of chunks) {
    const room = merged.length - offset;
    if (room <= 0) break;
    merged.set(chunk.subarray(0, room), offset);
    offset += Math.min(chunk.byteLength, room);
  }
  return new TextDecoder("utf-8").decode(merged);
}

function sleep(ms: number): Promise<void> {
  return ms <= 0 ? Promise.resolve() : new Promise((resolve) => setTimeout(resolve, ms));
}
