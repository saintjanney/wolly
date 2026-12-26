import test from "node:test";
import assert from "node:assert/strict";
import { parseRss, parseFeedDate, itemToArticle, feedUrls } from "./rss.ts";

// Shape of a MyJoyOnline item: full body in content:encoded, teaser in
// description, CDATA around creator and category.
const JOY_FEED = `<?xml version="1.0"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/"
     xmlns:dc="http://purl.org/dc/elements/1.1/">
<channel>
<title>MyJoyOnline</title>
<item>
  <title>GPRTU opposes auctioning broken-down vehicles after 21 days</title>
  <link>https://www.myjoyonline.com/gprtu-opposes-auctioning/</link>
  <dc:creator><![CDATA[Ebenezer Afanyi Dadzie]]></dc:creator>
  <pubDate>Sat, 12 Sep 2026 23:19:19 +0000</pubDate>
  <category><![CDATA[National]]></category>
  <category><![CDATA[Transport]]></category>
  <description><![CDATA[<p>The union has kicked against the proposal.</p>]]></description>
  <content:encoded><![CDATA[<p>The union has kicked against the proposal.</p><p>Its chairman said members were not consulted &amp; would resist.</p>]]></content:encoded>
</item>
</channel></rss>`;

// Shape of a Graphic item: no content:encoded, near-full body in description,
// .html suffix on the link.
const GRAPHIC_FEED = `<?xml version="1.0"?>
<rss version="2.0"><channel>
<item>
  <title>Policeman involved in alleged &#8216;hit-and-run&#8217; identified</title>
  <link>https://www.graphic.com.gh/news/politics/policeman-involved.html</link>
  <pubDate>Sat, 12 Sep 2026 16:21:49 +0000</pubDate>
  <description>&lt;p&gt;The police service has named the officer.&lt;/p&gt;</description>
</item>
</channel></rss>`;

test("parses items, namespaced tags and repeated categories", () => {
  const items = parseRss(JOY_FEED);
  assert.equal(items.length, 1);
  const item = items[0];
  assert.equal(item.creator, "Ebenezer Afanyi Dadzie");
  assert.deepEqual(item.categories, ["National", "Transport"]);
  assert.ok(item.contentEncoded?.includes("chairman"));
  assert.ok(!item.contentEncoded?.includes("CDATA"));
});

test("does not mistake the channel title for an item title", () => {
  const items = parseRss(JOY_FEED);
  assert.equal(items[0].title, "GPRTU opposes auctioning broken-down vehicles after 21 days");
});

test("returns an empty list for a feed with no items rather than throwing", () => {
  // Graphic's site-root feed is exactly this: valid RSS, zero items.
  assert.deepEqual(parseRss('<?xml version="1.0"?><rss><channel><title>x</title></channel></rss>'), []);
});

test("parses RFC-822 dates and rejects nonsense", () => {
  assert.equal(parseFeedDate("Sat, 12 Sep 2026 23:19:19 +0000"), "2026-09-12T23:19:19.000Z");
  assert.equal(parseFeedDate("Sat, 12 Sep 2026 16:21:49 +0000"), "2026-09-12T16:21:49.000Z");
  assert.equal(parseFeedDate("not a date"), null);
  assert.equal(parseFeedDate(undefined), null);
  assert.equal(parseFeedDate("Mon, 01 Jan 1601 00:00:00 +0000"), null);
});

test("MyJoyOnline shape: body from content:encoded, summary from description", () => {
  const article = itemToArticle(parseRss(JOY_FEED)[0]);
  assert.ok(article);
  assert.equal(article.author, "Ebenezer Afanyi Dadzie");
  assert.equal(article.section, "National");
  assert.equal(article.publishedAt, "2026-09-12T23:19:19.000Z");
  assert.equal(article.summary, "The union has kicked against the proposal.");
  assert.ok(article.body!.includes("would resist"), "body should be the longer content:encoded");
  assert.ok(article.body!.length > article.summary!.length);
  assert.ok(!article.body!.includes("<"), "body must be text, never markup");
  assert.ok(!article.body!.includes("&amp;"), "entities must be decoded");
});

test("Graphic shape: description is the body, summary is derived from it", () => {
  const article = itemToArticle(parseRss(GRAPHIC_FEED)[0]);
  assert.ok(article);
  assert.equal(article.title, "Policeman involved in alleged ‘hit-and-run’ identified");
  assert.equal(article.body, "The police service has named the officer.");
  assert.equal(article.summary, "The police service has named the officer.");
  assert.equal(article.url, "https://www.graphic.com.gh/news/politics/policeman-involved.html");
});

test("skips items missing a title or link instead of inserting junk", () => {
  const broken = '<rss><channel><item><title>No link</title></item>' +
    '<item><link>https://x.test/a</link></item></channel></rss>';
  const articles = parseRss(broken).map(itemToArticle).filter(Boolean);
  assert.equal(articles.length, 0);
});

test("feedUrls prefers config.feeds, falls back to feed_url, throws when neither", () => {
  const base = { id: "s", name: "S", home_url: "", strategy: "rss" as const,
    http_cache: {}, enabled: true, consecutive_failures: 0 };
  assert.deepEqual(
    feedUrls({ ...base, feed_url: null, config: { feeds: ["https://a.test/f", "https://b.test/f"] } }),
    ["https://a.test/f", "https://b.test/f"],
  );
  assert.deepEqual(
    feedUrls({ ...base, feed_url: "https://only.test/feed", config: {} }),
    ["https://only.test/feed"],
  );
  assert.throws(() => feedUrls({ ...base, feed_url: null, config: {} }), /neither feed_url nor config.feeds/);
});
