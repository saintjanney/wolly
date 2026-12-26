// Meta tag and article body extraction for the two sources that publish neither
// a feed nor an API: BFT and The Fourth Estate. Both carry the fields we need in
// <meta> tags, and neither emits JSON-LD (checked in M1, do not add an ld+json
// parser for them).

import { decodeEntities, htmlToText } from "./text.ts";

/**
 * All <meta> tags as a property/name -> content map. Handles either attribute
 * order and both quote styles, which is why this is not a single regex.
 */
export function parseMetaTags(html: string): Record<string, string> {
  const tags: Record<string, string> = {};
  // Only the head matters, and BFT pages are ~280 KB. Stop at </head> so we are
  // not running regexes over a quarter megabyte of body markup.
  const headEnd = html.search(/<\/head\s*>/i);
  const head = headEnd === -1 ? html.slice(0, 200_000) : html.slice(0, headEnd);

  for (const match of head.matchAll(/<meta\s+[^>]*>/gi)) {
    const tag = match[0];
    const key = tag.match(/(?:property|name)\s*=\s*["']([^"']+)["']/i);
    const value = tag.match(/content\s*=\s*["']([^"']*)["']/i);
    if (key && value) tags[key[1].toLowerCase()] = decodeEntities(value[1]);
  }
  return tags;
}

export interface PageMeta {
  title: string | null;
  summary: string | null;
  publishedAt: string | null;
  section: string | null;
  author: string | null;
  canonicalUrl: string | null;
}

export function readPageMeta(html: string): PageMeta {
  const tags = parseMetaTags(html);
  return {
    title: tags["og:title"] ?? tags["twitter:title"] ?? null,
    summary: tags["og:description"] ?? tags["description"] ?? null,
    publishedAt: parseIsoDate(tags["article:published_time"]),
    section: tags["article:section"] ?? null,
    author: tags["article:author"] ?? tags["author"] ?? null,
    canonicalUrl: tags["og:url"] ?? null,
  };
}

/** ISO-8601, which is what both sources emit. Null rather than an invalid date. */
export function parseIsoDate(value: string | undefined): string | null {
  if (!value) return null;
  const parsed = new Date(value.trim());
  if (Number.isNaN(parsed.getTime())) return null;
  const year = parsed.getUTCFullYear();
  if (year < 2000 || year > 2100) return null;
  return parsed.toISOString();
}

/**
 * Body text from the first <article> element, falling back to <main>. Returns
 * null rather than guessing: a wrong guess stores navigation chrome as article
 * text, which then feeds the story prompt.
 */
export function extractArticleBody(html: string): string | null {
  const block = matchBalancedish(html, "article") ?? matchBalancedish(html, "main");
  if (!block) return null;
  const text = htmlToText(block);
  // Short results are almost always chrome rather than an article.
  return text.length >= 200 ? text : null;
}

/**
 * Contents of the first <tag>...</tag>, tolerating one level of nesting of the
 * same tag. A real parser would be better; this is enough for two known sites
 * and avoids a DOM dependency in the processor.
 */
function matchBalancedish(html: string, tag: string): string | null {
  const open = new RegExp(`<${tag}(?:\\s[^>]*)?>`, "i");
  const start = html.search(open);
  if (start === -1) return null;

  const openTag = html.match(open)![0];
  const from = start + openTag.length;
  const scanner = new RegExp(`<${tag}(?:\\s[^>]*)?>|</${tag}\\s*>`, "gi");
  scanner.lastIndex = from;

  let depth = 1;
  let found: RegExpExecArray | null;
  while ((found = scanner.exec(html)) !== null) {
    depth += found[0].startsWith("</") ? -1 : 1;
    if (depth === 0) return html.slice(from, found.index);
  }
  return html.slice(from);
}

/** Absolute, same-origin links whose path matches `pattern`. */
export function extractLinks(html: string, origin: string, pattern: string): string[] {
  const links = new Set<string>();
  for (const match of html.matchAll(/<a\s[^>]*href\s*=\s*["']([^"']+)["']/gi)) {
    const href = decodeEntities(match[1]).trim();
    if (!href || href.startsWith("#") || href.startsWith("mailto:")) continue;
    let absolute: URL;
    try {
      absolute = new URL(href, origin);
    } catch {
      continue;
    }
    if (absolute.origin !== new URL(origin).origin) continue;
    if (!absolute.pathname.includes(pattern)) continue;
    links.add(absolute.toString());
  }
  return Array.from(links);
}

/** <loc> values from a sitemap urlset. Index sitemaps are resolved by the caller. */
export function extractSitemapUrls(xml: string): string[] {
  return Array.from(xml.matchAll(/<loc>\s*([\s\S]*?)\s*<\/loc>/gi))
    .map((match) => decodeEntities(match[1]).trim())
    .filter((url) => url.startsWith("http"));
}
