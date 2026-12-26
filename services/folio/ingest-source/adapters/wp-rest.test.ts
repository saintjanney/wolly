import test from "node:test";
import assert from "node:assert/strict";
import { sectionFromClassList, postToArticle } from "./wp-rest.ts";

test("takes the first topical category and skips placement ones", () => {
  // Citinewsroom's real shape: placement categories first, subject later.
  assert.equal(
    sectionFromClassList(["post-1", "category-featured", "category-slider", "category-top-stories", "category-politics", "tag-npp"]),
    "politics",
  );
  assert.equal(sectionFromClassList(["category-regional-news"]), "regional news");
});

test("returns null when a post has only placement categories", () => {
  // Roughly a quarter of Citinewsroom posts look like this. Null is the honest
  // answer; inventing a section would be worse.
  assert.equal(sectionFromClassList(["category-featured", "category-slider", "category-top-stories"]), null);
  assert.equal(sectionFromClassList(undefined), null);
  assert.equal(sectionFromClassList([]), null);
});

test("treats date_gmt as UTC even though WordPress omits the designator", () => {
  const article = postToArticle({
    link: "https://www.citinewsroom.com/2026/09/ivan-baidoo/",
    date_gmt: "2026-09-12T21:49:14",
    title: { rendered: "Central University law student to be buried" },
    excerpt: { rendered: "<p>The funeral is set for Sept. 19.</p>" },
    content: { rendered: "<p>Full body text here.</p>" },
    class_list: ["category-general"],
  })!;
  assert.equal(article.publishedAt, "2026-09-12T21:49:14.000Z");
  assert.equal(article.summary, "The funeral is set for Sept. 19.");
  assert.equal(article.body, "Full body text here.");
  assert.equal(article.section, "general");
  assert.equal(article.author, null, "author is a numeric id only, so it stays null");
});

test("falls back to a truncated body when the excerpt is empty", () => {
  const long = "Sentence here. ".repeat(60);
  const article = postToArticle({
    link: "https://x.test/a", date_gmt: "2026-09-12T00:00:00",
    title: { rendered: "T" }, excerpt: { rendered: "" }, content: { rendered: `<p>${long}</p>` },
  })!;
  assert.ok(article.summary!.length <= 401, "summary is capped");
  assert.ok(article.summary!.endsWith("…"));
});

test("skips posts without a title or link", () => {
  assert.equal(postToArticle({ link: "https://x.test/a", date_gmt: "2026-09-12T00:00:00" }), null);
  assert.equal(postToArticle({ title: { rendered: "No link" } }), null);
});
