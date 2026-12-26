// WordPress REST API adapter. Used by citinewsroom, whose RSS is disabled
// (/feed 302s to the homepage) but whose wp-json endpoint is open and richer
// than the feed would have been.

import { htmlToText, truncateWords } from "../../_shared/text.ts";
import { parseIsoDate } from "../../_shared/meta.ts";
import type { AdapterContext, AdapterResult, RawArticle } from "./types.ts";

/** WordPress class_list entries that describe placement, not subject matter. */
const NON_TOPICAL = new Set([
  "featured", "slider", "top-stories", "uncategorized", "uncategorised",
  "news", "latest", "home", "headlines", "trending",
]);

interface WpPost {
  link?: string;
  date_gmt?: string;
  title?: { rendered?: string };
  excerpt?: { rendered?: string };
  content?: { rendered?: string };
  class_list?: string[];
}

/**
 * Subject category from class_list. WordPress emits `category-{slug}` entries
 * free of charge; resolving the numeric `categories` ids would cost an extra
 * request per run for a field we only use as a label.
 */
export function sectionFromClassList(classList: string[] | undefined): string | null {
  if (!Array.isArray(classList)) return null;
  for (const entry of classList) {
    if (!entry.startsWith("category-")) continue;
    const slug = entry.slice("category-".length);
    if (NON_TOPICAL.has(slug)) continue;
    return slug.replace(/-/g, " ");
  }
  return null;
}

export function postToArticle(post: WpPost): RawArticle | null {
  const title = post.title?.rendered ? htmlToText(post.title.rendered) : "";
  const link = post.link?.trim();
  if (!title || !link) return null;

  const body = post.content?.rendered ? htmlToText(post.content.rendered) : null;
  const excerpt = post.excerpt?.rendered ? htmlToText(post.excerpt.rendered) : null;

  return {
    url: link,
    title,
    summary: excerpt || (body ? truncateWords(body, 400) : null),
    body: body || null,
    // coauthors and author are numeric ids only; resolving them would cost a
    // request per run for a field the story prompt does not use.
    author: null,
    section: sectionFromClassList(post.class_list),
    // date_gmt is UTC but omits the timezone designator, so say so explicitly.
    publishedAt: parseIsoDate(post.date_gmt ? `${post.date_gmt}Z` : undefined),
  };
}

export const wpRestAdapter = async (
  { source, http }: AdapterContext,
): Promise<AdapterResult> => {
  const config = source.config ?? {};
  const baseUrl = String(config.base_url ?? "");
  if (!baseUrl) throw new Error(`source ${source.id} has no config.base_url`);

  const perPage = Math.min(Number(config.per_page ?? 100), 100);
  const fields = String(config.fields ?? "id,date_gmt,link,title,excerpt,content,class_list");

  // Look back from the last successful fetch, with a floor of 48 hours so a
  // gap in the schedule does not silently lose a day. ?after= is what keeps
  // this cheap; the unfiltered response is ~40% larger.
  const since = new Date(Date.now() - 48 * 3600_000);
  const url = `${baseUrl}?per_page=${perPage}&orderby=date&order=desc` +
    `&after=${encodeURIComponent(since.toISOString().replace(/\.\d+Z$/, ""))}` +
    `&_fields=${encodeURIComponent(fields)}`;

  const response = await http.get(url, source.http_cache ?? {}, "application/json");
  if (response.notModified) {
    return { items: [], httpCache: { [url]: response.cache }, notModified: [url] };
  }

  let posts: WpPost[];
  try {
    posts = JSON.parse(response.body);
  } catch (error) {
    throw new Error(`wp-rest returned non-JSON: ${(error as Error).message}`);
  }
  if (!Array.isArray(posts)) {
    throw new Error("wp-rest response was not an array");
  }

  const items: RawArticle[] = [];
  for (const post of posts) {
    const article = postToArticle(post);
    if (article) items.push(article);
  }

  return { items, httpCache: { [url]: response.cache }, notModified: [] };
};
