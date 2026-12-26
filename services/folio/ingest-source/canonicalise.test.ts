import test from "node:test";
import assert from "node:assert/strict";
import { canonicaliseUrl, sha256Hex, canonicalKey } from "./canonicalise.ts";

test("strips www, trailing slash and scheme differences", () => {
  assert.equal(
    canonicaliseUrl("https://www.myjoyonline.com/gprtu-opposes-auctioning/"),
    "https://myjoyonline.com/gprtu-opposes-auctioning",
  );
  assert.equal(
    canonicaliseUrl("http://MyJoyOnline.com/Foo"),
    "https://myjoyonline.com/Foo",
    "host lowercases, path case is preserved because paths are case-sensitive",
  );
});

test("drops query and fragment by default", () => {
  assert.equal(
    canonicaliseUrl("https://citinewsroom.com/2026/09/story/?utm_source=x&fbclid=y#top"),
    "https://citinewsroom.com/2026/09/story",
  );
});

test("keeps query params a source genuinely needs", () => {
  assert.equal(
    canonicaliseUrl("https://example.com/index.php?id=42&utm_source=x", { keepParams: ["id"] }),
    "https://example.com/index.php?id=42",
  );
});

test("strips AMP variants", () => {
  assert.equal(canonicaliseUrl("https://example.com/story/amp"), "https://example.com/story");
  assert.equal(canonicaliseUrl("https://example.com/story/amp/"), "https://example.com/story");
});

test("keeps graphic's .html suffix, which is part of the article identity", () => {
  assert.equal(
    canonicaliseUrl("https://www.graphic.com.gh/news/politics/ghanas-image-sinking.html"),
    "https://graphic.com.gh/news/politics/ghanas-image-sinking.html",
  );
});

test("collapses duplicate slashes", () => {
  assert.equal(canonicaliseUrl("https://example.com//a///b/"), "https://example.com/a/b");
});

test("the two Peace FM URL forms collapse to one hash once the adapter normalises them", async () => {
  // The site links /article/{slug}; the API returns /local/news/{slug}. The
  // adapter rewrites to the canonical form, and both must then agree.
  const slug = "406879-rwanda-inside-the-juvenile-prison";
  const fromSite = await canonicalKey(`https://www.peacefmonline.com/article/${slug}`);
  const fromApi = await canonicalKey(`https://peacefmonline.com/article/${slug}`);
  assert.equal(fromSite.hash, fromApi.hash);
  assert.equal(fromSite.url, `https://peacefmonline.com/article/${slug}`);
});

test("hashing is sha256 and stable", async () => {
  assert.equal(
    await sha256Hex("abc"),
    "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
  );
});
