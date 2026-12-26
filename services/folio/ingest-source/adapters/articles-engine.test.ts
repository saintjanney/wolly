import test from "node:test";
import assert from "node:assert/strict";
import { canonicalPeaceFmUrl, engineToArticle } from "./articles-engine.ts";

const SLUG = "406879-rwanda-inside-the-juvenile-prison-where-education-offers-a-second-chance";

test("builds one canonical URL, which is what stops double-storing", () => {
  // The site links /article/{slug}; the API returns /local/news/{slug}.
  assert.equal(canonicalPeaceFmUrl(SLUG), `https://peacefmonline.com/article/${SLUG}`);
});

test("maps the list response and records syndication", () => {
  const article = engineToArticle({
    article_id: "406879", main_title: "Rwanda: Inside The Juvenile Prison",
    main_summary: "From a distance, the compound looks like any other prison.",
    slug: SLUG, created_at: "2026-09-12T19:33:33.000000Z",
    posted_by: "Rebecca", source: "www.newtimes.co.rw",
    section: { section_name: "Local News" }, category: { category_name: "General News" },
  })!;
  assert.equal(article.url, `https://peacefmonline.com/article/${SLUG}`);
  assert.equal(article.canonicalUrl, article.url);
  // Six-digit microseconds; a strict RFC-3339 parser would choke on this.
  assert.equal(article.publishedAt, "2026-09-12T19:33:33.000Z");
  assert.equal(article.section, "Local News");
  assert.equal(article.author, "Rebecca");
  assert.equal(article.syndicatedFrom, "www.newtimes.co.rw");
  assert.equal(article.body, null, "body needs a detail request, supplied by enrich()");
});

test("does not record Peace FM as syndicating from itself", () => {
  for (const source of ["Peacefmonline.com", "Peacefmonline.com/Ghana", "peacefmonline.com"]) {
    assert.equal(engineToArticle({ main_title: "T", slug: SLUG, source })!.syndicatedFrom, null, source);
  }
  assert.equal(engineToArticle({ main_title: "T", slug: SLUG, source: "graphiconline" })!.syndicatedFrom, "graphiconline");
});

test("falls back to category when section is absent", () => {
  const article = engineToArticle({ main_title: "T", slug: SLUG, category: { category_name: "Football/Soccer" } })!;
  assert.equal(article.section, "Football/Soccer");
});

test("skips entries without a title or slug", () => {
  assert.equal(engineToArticle({ slug: SLUG }), null);
  assert.equal(engineToArticle({ main_title: "No slug" }), null);
});
