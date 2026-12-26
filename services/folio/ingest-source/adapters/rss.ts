// RSS 2.0 adapter. Covers myjoyonline (one feed, full body in content:encoded)
// and graphic (six category feeds, near-full body in description).
//
// Hand-rolled rather than pulling in a DOM or XML dependency: PRD §14 warns
// against casual dependencies in the worker, and we control exactly which feeds we
// parse. Both are well-formed RSS 2.0 from mainstream CMSes (WordPress, Joomla).
// If a third feed shape ever fights this, reach for a real parser rather than
// growing the regexes.

import { htmlToText, truncateWords, unwrapCdata } from "../../_shared/text.ts";
import type { AdapterContext, AdapterResult, RawArticle } from "./types.ts";
import type { HttpCache } from "../../_shared/http.ts";

export interface RssItem {
  title?: string;
  link?: string;
  description?: string;
  contentEncoded?: string;
  pubDate?: string;
  creator?: string;
  categories: string[];
}

/** Extract the text content of the first `<name>` element in `block`. */
function firstTag(block: string, name: string): string | undefined {
  const pattern = new RegExp(`<${name}(?:\\s[^>]*)?>([\\s\\S]*?)</${name}\\s*>`, "i");
  const match = block.match(pattern);
  return match ? unwrapCdata(match[1]).trim() : undefined;
}

function allTags(block: string, name: string): string[] {
  const pattern = new RegExp(`<${name}(?:\\s[^>]*)?>([\\s\\S]*?)</${name}\\s*>`, "gi");
  return Array.from(block.matchAll(pattern))
    .map((match) => unwrapCdata(match[1]).trim())
    .filter((value) => value.length > 0);
}

export function parseRss(xml: string): RssItem[] {
  const items: RssItem[] = [];
  for (const match of xml.matchAll(/<item(?:\s[^>]*)?>([\s\S]*?)<\/item\s*>/gi)) {
    const block = match[1];
    items.push({
      title: firstTag(block, "title"),
      link: firstTag(block, "link"),
      description: firstTag(block, "description"),
      contentEncoded: firstTag(block, "content:encoded"),
      pubDate: firstTag(block, "pubDate"),
      creator: firstTag(block, "dc:creator") ?? firstTag(block, "author"),
      categories: allTags(block, "category"),
    });
  }
  return items;
}

/**
 * RFC-822 (both feeds) with an ISO-8601 fallback. Returns null rather than an
 * invalid Date so a malformed date costs us one column, not the whole item.
 */
export function parseFeedDate(value: string | undefined): string | null {
  if (!value) return null;
  const parsed = new Date(value.trim());
  if (Number.isNaN(parsed.getTime())) return null;
  // Guard against a feed emitting something absurd after a redesign.
  const year = parsed.getUTCFullYear();
  if (year < 2000 || year > 2100) return null;
  return parsed.toISOString();
}

export function itemToArticle(item: RssItem): RawArticle | null {
  const title = item.title ? htmlToText(item.title) : "";
  const link = item.link?.trim();
  if (!title || !link) return null;

  // myjoyonline: content:encoded is the article, description a ~370 char teaser.
  // graphic: no content:encoded, description carries near-full body.
  const bodyHtml = item.contentEncoded ?? item.description;
  const body = bodyHtml ? htmlToText(bodyHtml) : null;

  let summary: string | null = null;
  if (item.contentEncoded && item.description) {
    summary = htmlToText(item.description) || null;
  } else if (body) {
    summary = truncateWords(body, 400);
  }

  return {
    url: link,
    title,
    summary,
    body: body || null,
    author: item.creator ? htmlToText(item.creator) || null : null,
    section: item.categories.length > 0 ? htmlToText(item.categories[0]) || null : null,
    publishedAt: parseFeedDate(item.pubDate),
  };
}

/** Feed URLs for a source: one `feed_url`, or a `config.feeds` list. */
export function feedUrls(source: AdapterContext["source"]): string[] {
  const configured = source.config?.feeds;
  if (Array.isArray(configured) && configured.length > 0) {
    return configured.filter((value): value is string => typeof value === "string");
  }
  if (source.feed_url) return [source.feed_url];
  throw new Error(`source ${source.id} has neither feed_url nor config.feeds`);
}

export const rssAdapter = async (
  { source, http }: AdapterContext,
): Promise<AdapterResult> => {
  const items: RawArticle[] = [];
  const httpCache: HttpCache = {};
  const notModified: string[] = [];
  const seen = new Set<string>();

  for (const url of feedUrls(source)) {
    const response = await http.get(
      url,
      source.http_cache ?? {},
      "application/rss+xml, application/xml, text/xml;q=0.9, */*;q=0.8",
    );
    httpCache[url] = response.cache;

    if (response.notModified) {
      notModified.push(url);
      continue;
    }

    for (const item of parseRss(response.body)) {
      const article = itemToArticle(item);
      // Graphic's category feeds overlap (a politics piece also appears under
      // general-news), so de-dupe within the run before hitting the database.
      if (article && !seen.has(article.url)) {
        seen.add(article.url);
        items.push(article);
      }
    }
  }

  return { items, httpCache, notModified };
};
