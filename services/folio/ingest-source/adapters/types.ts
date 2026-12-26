import type { HttpCache, PoliteFetcher } from "../../_shared/http.ts";

/** A row of `sources`, as the adapters see it. */
export interface SourceRow {
  id: string;
  name: string;
  home_url: string;
  strategy: "rss" | "api" | "scrape" | "sitemap";
  feed_url: string | null;
  config: Record<string, unknown>;
  http_cache: HttpCache;
  enabled: boolean;
  consecutive_failures: number;
}

/** One article as an adapter produces it, before canonicalisation and insert. */
export interface RawArticle {
  /** Absolute URL. Canonicalised by the caller unless `canonicalUrl` is set. */
  url: string;
  /** Set when the adapter knows the canonical form better than the rules do. */
  canonicalUrl?: string;
  title: string;
  summary?: string | null;
  body?: string | null;
  author?: string | null;
  section?: string | null;
  /** Originating outlet for wire copy, when the source tells us. */
  syndicatedFrom?: string | null;
  /** ISO-8601. Null when the source gives us nothing trustworthy. */
  publishedAt?: string | null;
}

export interface AdapterResult {
  items: RawArticle[];
  /** Validators to persist back to sources.http_cache. */
  httpCache: HttpCache;
  /** Feed or index URLs that answered 304 and were skipped. */
  notModified: string[];
  /**
   * Fetch the fields a discovery document could not supply.
   *
   * BFT and The Fourth Estate publish no date and no body in their index pages,
   * so each article needs its own request. The orchestrator calls this only for
   * articles not already in the database, honouring PRD §6's "do not fetch pages
   * for articles you already have", and stops at `enrichLimit` per run.
   *
   * An item that still has no publishedAt after this phase is dropped rather
   * than stored half-populated; the next run will see it again.
   */
  enrich?: (article: RawArticle) => Promise<Partial<RawArticle>>;
  /** Maximum enrich() calls per invocation. BFT article pages are ~280 KB. */
  enrichLimit?: number;
}

export interface AdapterContext {
  source: SourceRow;
  http: PoliteFetcher;
}

export type Adapter = (context: AdapterContext) => Promise<AdapterResult>;
