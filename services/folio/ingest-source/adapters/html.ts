// The two sources with neither a feed nor an API: BFT (discovery from index
// pages) and The Fourth Estate (discovery from a sitemap). Discovery differs,
// enrichment is identical: fetch the article, read its <meta> tags.

import { extractArticleBody, extractLinks, extractSitemapUrls, readPageMeta } from "../../_shared/meta.ts";
import { htmlToText, truncateWords } from "../../_shared/text.ts";
import type { AdapterContext, AdapterResult, RawArticle } from "./types.ts";
import type { HttpCache } from "../../_shared/http.ts";

/**
 * Enrichment shared by both. Returns publishedAt, and body only when the source
 * config permits it: docs/sources.md records the decision not to store The
 * Fourth Estate's article text.
 */
function makeEnrich(context: AdapterContext, bodyAllowed: boolean) {
  return async (article: RawArticle): Promise<Partial<RawArticle>> => {
    const response = await context.http.get(article.url, {}, "text/html");
    const meta = readPageMeta(response.body);

    const summary = meta.summary ? htmlToText(meta.summary) : null;
    const body = bodyAllowed ? extractArticleBody(response.body) : null;

    return {
      title: meta.title ? htmlToText(meta.title) : article.title,
      summary: summary ?? (body ? truncateWords(body, 400) : null),
      body,
      section: meta.section ?? null,
      author: meta.author ?? null,
      publishedAt: meta.publishedAt,
    };
  };
}

/** BFT: index pages carry clean <a href="/article/{slug}"> links. */
export const scrapeAdapter = async (context: AdapterContext): Promise<AdapterResult> => {
  const { source, http } = context;
  const config = source.config ?? {};
  const indexPaths = Array.isArray(config.index_paths) ? config.index_paths : ["/"];
  const pattern = String(config.article_link_pattern ?? "/article/");

  const httpCache: HttpCache = {};
  const seen = new Set<string>();
  const items: RawArticle[] = [];

  for (const path of indexPaths) {
    const url = new URL(String(path), source.home_url).toString();
    const response = await http.get(url, source.http_cache ?? {}, "text/html");
    httpCache[url] = response.cache;
    if (response.notModified) continue;

    for (const link of extractLinks(response.body, source.home_url, pattern)) {
      if (seen.has(link)) continue;
      seen.add(link);
      // Title and date both come from the article page; a link on its own is
      // not yet storable, which is why enrich() is mandatory for this source.
      items.push({ url: link, title: "", publishedAt: null });
    }
  }

  return {
    items,
    httpCache,
    notModified: [],
    enrich: makeEnrich(context, config.body_allowed !== false),
    enrichLimit: Number(config.max_article_fetches_per_run ?? 10),
  };
};

/** The Fourth Estate: a flat sitemap whose lastmod tracks regeneration, not publication. */
export const sitemapAdapter = async (context: AdapterContext): Promise<AdapterResult> => {
  const { source, http } = context;
  const config = source.config ?? {};
  const sitemapUrl = String(config.sitemap_url ?? "");
  if (!sitemapUrl) throw new Error(`source ${source.id} has no config.sitemap_url`);

  const response = await http.get(sitemapUrl, source.http_cache ?? {}, "application/xml");
  const httpCache: HttpCache = { [sitemapUrl]: response.cache };
  if (response.notModified) {
    return { items: [], httpCache, notModified: [sitemapUrl] };
  }

  // Article URLs carry a /YYYY/MM/ segment; section pages do not. That is the
  // only reliable way to tell them apart, because lastmod is regenerated for
  // every entry on every build.
  const articleUrls = extractSitemapUrls(response.body)
    .filter((url) => /\/20\d{2}\/\d{2}\//.test(url));

  // Newest first, so a per-run cap spends its budget on recent pieces.
  articleUrls.sort((a, b) => b.localeCompare(a));

  return {
    items: articleUrls.map((url) => ({ url, title: "", publishedAt: null })),
    httpCache,
    notModified: [],
    enrich: makeEnrich(context, config.body_allowed !== false),
    enrichLimit: Number(config.max_article_fetches_per_run ?? 10),
  };
};
