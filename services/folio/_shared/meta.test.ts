import test from "node:test";
import assert from "node:assert/strict";
import { parseMetaTags, readPageMeta, parseIsoDate, extractArticleBody, extractLinks, extractSitemapUrls } from "./meta.ts";

test("parses meta tags in either attribute order and quote style", () => {
  const html = `<head>
    <meta property="og:title" content="Fruit juice excise duty removal">
    <meta content='A description here' name='description'/>
    <meta property="article:published_time" content="2026-09-11T13:32:43.239Z">
  </head><body><meta property="og:title" content="body tag ignored"></body>`;
  const tags = parseMetaTags(html);
  assert.equal(tags["og:title"], "Fruit juice excise duty removal");
  assert.equal(tags["description"], "A description here");
  assert.equal(tags["article:published_time"], "2026-09-11T13:32:43.239Z");
});

test("stops at </head> so a 280 KB body is never scanned", () => {
  const html = `<head><meta property="og:title" content="real"></head><body>${"x".repeat(50_000)}<meta property="og:title" content="fake"></body>`;
  assert.equal(parseMetaTags(html)["og:title"], "real");
});

test("decodes entities in meta content", () => {
  const tags = parseMetaTags(`<head><meta property="og:title" content="Fish &amp; Chips &#8217;n stuff"></head>`);
  assert.equal(tags["og:title"], "Fish & Chips ’n stuff");
});

test("readPageMeta maps the fields BFT and the Fourth Estate actually emit", () => {
  // The Fourth Estate: the richer of the two.
  const fourthEstate = `<head>
    <meta property="og:title" content="Illegal charges rock Foreign Affairs Ministry">
    <meta property="og:description" content="What should cost GHS200 is allegedly costing more.">
    <meta property="article:published_time" content="2026-09-02T05:00:00.000Z">
    <meta property="article:section" content="Anti-Corruption">
    <meta property="article:author" content="Prinsella Vera Aidoo">
  </head>`;
  assert.deepEqual(readPageMeta(fourthEstate), {
    title: "Illegal charges rock Foreign Affairs Ministry",
    summary: "What should cost GHS200 is allegedly costing more.",
    publishedAt: "2026-09-02T05:00:00.000Z",
    section: "Anti-Corruption",
    author: "Prinsella Vera Aidoo",
    canonicalUrl: null,
  });
  // BFT: no section, no author. Those columns stay null rather than guessed.
  const bft = `<head><meta property="og:title" content="T"><meta property="article:published_time" content="2026-09-11T13:32:43.239Z"></head>`;
  const meta = readPageMeta(bft);
  assert.equal(meta.section, null);
  assert.equal(meta.author, null);
  assert.equal(meta.publishedAt, "2026-09-11T13:32:43.239Z");
});

test("parseIsoDate rejects junk and out-of-range years", () => {
  assert.equal(parseIsoDate("2026-09-11T13:32:43.239Z"), "2026-09-11T13:32:43.239Z");
  assert.equal(parseIsoDate("nonsense"), null);
  assert.equal(parseIsoDate(undefined), null);
  assert.equal(parseIsoDate("1200-01-01T00:00:00Z"), null);
});

test("extractArticleBody handles a nested <article> and stops at the right close tag", () => {
  const filler = "Real article sentence. ".repeat(20);
  const html = `<div><article><p>${filler}</p><article><p>related teaser</p></article><p>tail sentence.</p></article><footer>site footer</footer></div>`;
  const body = extractArticleBody(html)!;
  assert.ok(body.includes("tail sentence."), "should reach the outer closing tag");
  assert.ok(!body.includes("site footer"), "should not run past it");
});

test("extractArticleBody returns null for chrome rather than storing navigation as article text", () => {
  assert.equal(extractArticleBody("<article><p>Share this</p></article>"), null);
  assert.equal(extractArticleBody("<div>no article element</div>"), null);
});

test("extractLinks resolves relative hrefs and rejects other origins", () => {
  const html = `<a href="/article/one">1</a>
    <a href="https://thebftonline.com/article/two">2</a>
    <a href="https://evil.test/article/three">3</a>
    <a href="/markets">not an article</a>
    <a href="#top">anchor</a><a href="mailto:x@y.test">mail</a>
    <a href="/article/one">duplicate</a>`;
  assert.deepEqual(extractLinks(html, "https://thebftonline.com", "/article/"), [
    "https://thebftonline.com/article/one",
    "https://thebftonline.com/article/two",
  ]);
});

test("extractSitemapUrls pulls loc values and ignores non-http entries", () => {
  const xml = `<urlset><url><loc>https://a.test/2026/09/x</loc><lastmod>2026-09-12</lastmod></url>
    <url><loc>  https://a.test/2026/08/y  </loc></url><url><loc>/relative</loc></url></urlset>`;
  assert.deepEqual(extractSitemapUrls(xml), ["https://a.test/2026/09/x", "https://a.test/2026/08/y"]);
});
