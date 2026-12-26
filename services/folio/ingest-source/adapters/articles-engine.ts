// Peace FM's JSON API. The public site is a Nuxt app that renders its article
// lists client-side, so its HTML is not worth scraping; this API backs it and
// its robots.txt allows everything.

import { htmlToText, truncateWords } from "../../_shared/text.ts";
import { parseIsoDate } from "../../_shared/meta.ts";
import type { AdapterContext, AdapterResult, RawArticle } from "./types.ts";

/** `source` values meaning "written here" rather than naming another outlet. */
const OWN_CONTENT = /^peacefmonline\.com/i;

interface EngineArticle {
  article_id?: string | number;
  main_title?: string;
  main_summary?: string;
  main_description?: string;
  slug?: string;
  created_at?: string;
  posted_by?: string;
  source?: string;
  section?: { section_name?: string };
  category?: { category_name?: string };
}

/**
 * Canonical URL for a Peace FM article.
 *
 * The site links /article/{slug} while the API returns
 * /local/news/{slug}; both carry the same {article_id}-{slug}. Building one
 * form here is what stops every Peace FM article being stored twice.
 */
export function canonicalPeaceFmUrl(slug: string): string {
  return `https://peacefmonline.com/article/${slug}`;
}

export function engineToArticle(item: EngineArticle): RawArticle | null {
  const title = item.main_title ? htmlToText(item.main_title) : "";
  const slug = item.slug?.trim();
  if (!title || !slug) return null;

  const url = canonicalPeaceFmUrl(slug);
  const summary = item.main_summary ? htmlToText(item.main_summary) : null;
  const syndicated = item.source?.trim();

  return {
    url,
    canonicalUrl: url,
    title,
    summary,
    body: null, // supplied by enrich(), which costs one request per article
    author: item.posted_by?.trim() || null,
    section: item.section?.section_name?.trim() ||
      item.category?.category_name?.trim() || null,
    // Peace FM republishes heavily and names the originating outlet. Free
    // signal for the wire-copy dedupe problem in PRD §5.
    syndicatedFrom: syndicated && !OWN_CONTENT.test(syndicated) ? syndicated : null,
    publishedAt: parseIsoDate(item.created_at),
  };
}

export const articlesEngineAdapter = async (
  { source, http }: AdapterContext,
): Promise<AdapterResult> => {
  const config = source.config ?? {};
  const baseUrl = String(config.base_url ?? "").replace(/\/+$/, "");
  if (!baseUrl) throw new Error(`source ${source.id} has no config.base_url`);

  const sectionIds = Array.isArray(config.section_ids) ? config.section_ids : [];
  if (sectionIds.length === 0) throw new Error(`source ${source.id} has no config.section_ids`);
  const pageSize = Number(config.page_size ?? 50);

  const items: RawArticle[] = [];
  const seen = new Set<string>();
  const httpCache: Record<string, { etag?: string; last_modified?: string }> = {};

  for (const sectionId of sectionIds) {
    const url = `${baseUrl}/v1/articles?page=1&page_size=${pageSize}` +
      `&section_id=${encodeURIComponent(String(sectionId))}&category_id=`;
    const response = await http.get(url, source.http_cache ?? {}, "application/json");
    httpCache[url] = response.cache;
    if (response.notModified) continue;

    let payload: { data?: EngineArticle[] };
    try {
      payload = JSON.parse(response.body);
    } catch (error) {
      throw new Error(`articles-engine returned non-JSON: ${(error as Error).message}`);
    }

    for (const entry of payload.data ?? []) {
      const article = engineToArticle(entry);
      if (article && !seen.has(article.url)) {
        seen.add(article.url);
        items.push(article);
      }
    }
  }

  // Bodies live on a detail endpoint, one request each. The list already gives
  // us a ~250 char summary, so a missing body costs us depth, not the article.
  const enrich = async (article: RawArticle): Promise<Partial<RawArticle>> => {
    const id = article.url.match(/\/article\/(\d+)-/)?.[1];
    if (!id) return {};
    const response = await http.get(
      `${baseUrl}/v1/articles/${id}`,
      {},
      "application/json",
    );
    const detail = JSON.parse(response.body)?.data as EngineArticle | undefined;
    const body = detail?.main_description ? htmlToText(detail.main_description) : null;
    if (!body) return {};
    return { body, summary: article.summary ?? truncateWords(body, 400) };
  };

  return {
    items,
    httpCache,
    notModified: [],
    enrich,
    enrichLimit: Number(config.max_detail_fetches_per_run ?? 15),
  };
};
