import { PoliteFetcher, DEFAULT_USER_AGENT } from "../_shared/http.ts";
import { canonicalKey } from "./canonicalise.ts";
import { rssAdapter } from "./adapters/rss.ts";
import { wpRestAdapter } from "./adapters/wp-rest.ts";
import { articlesEngineAdapter } from "./adapters/articles-engine.ts";
import { scrapeAdapter, sitemapAdapter } from "./adapters/html.ts";
import type { Adapter, SourceRow, RawArticle } from "./adapters/types.ts";

function selectAdapter(source: SourceRow): Adapter | undefined {
  switch (source.strategy) {
    case "rss":
      return rssAdapter;
    case "scrape":
      return scrapeAdapter;
    case "sitemap":
      return sitemapAdapter;
    case "api":
      switch (String(source.config?.kind ?? "")) {
        case "wp-rest":
          return wpRestAdapter;
        case "articles-engine":
          return articlesEngineAdapter;
        default:
          return undefined;
      }
    default:
      return undefined;
  }
}

export async function ingest(source: SourceRow, lookup: (hashes: string[]) => Promise<Set<string>>) {
  const adapter = selectAdapter(source);
  if (!adapter) throw new Error("unknown source strategy");
  const http = new PoliteFetcher({ userAgent: process.env.FOLIO_USER_AGENT ?? DEFAULT_USER_AGENT });
  const result = await adapter({ source, http });
  // Canonicalise and collapse duplicates within this run. Graphic's category
  // feeds overlap, and Peace FM exposes one article at two URLs.
  const byHash = new Map<string, { article: RawArticle; url: string }>();
  for (const article of result.items) {
    const { url, hash } = await canonicalKey(article.canonicalUrl ?? article.url);
    if (!byHash.has(hash)) byHash.set(hash, { article, url });
  }

  // PRD §6: do not fetch pages for articles we already have.
  const known = await lookup(Array.from(byHash.keys()));
  const fresh = Array.from(byHash.entries()).filter(([hash]) => !known.has(hash));
  let attempts = 0;

  const limit = result.enrich ? (result.enrichLimit ?? 10) : 0;
  const rows = [];

  for (const [hash, { article, url }] of fresh) {
    let merged = article;

    if (result.enrich && attempts < limit) {
      attempts++;
      try {
        const extra = await result.enrich({ ...article, url });
        merged = mergeArticle(article, extra);
      } catch {
        // One unreachable article must not fail the run. It stays undiscovered
        // and the next invocation will try again.
        continue;
      }
    }

    // Sources that need enrichment have no title or date until they get it.
    // Storing a row without them would be worse than storing nothing, and it
    // would never be retried because the URL would already be known.
    if (!merged.title || !merged.publishedAt) {
      continue;
    }

    rows.push({
      source_id: source.id,
      url,
      url_hash: hash,
      title: merged.title,
      summary: merged.summary ?? null,
      body: merged.body ?? null,
      author: merged.author ?? null,
      section: merged.section ?? null,
      syndicated_from: merged.syndicatedFrom ?? null,
      published_at: merged.publishedAt ?? null,
    });
  }

  return { articles: rows, cache: result.httpCache, found: result.items.length };
}

function mergeArticle(base: RawArticle, extra: Partial<RawArticle>): RawArticle {
  const merged = { ...base };
  for (const [key, value] of Object.entries(extra)) {
    if (value === null || value === undefined || value === "") continue;
    const current = (merged as Record<string, unknown>)[key];
    if (current === null || current === undefined || current === "") {
      (merged as Record<string, unknown>)[key] = value;
    }
  }
  return merged;
}
