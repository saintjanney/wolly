import test from "node:test";
import assert from "node:assert/strict";
import { decodeEntities, htmlToText, truncateWords, unwrapCdata } from "./text.ts";

test("decodes named, decimal and hex entities", () => {
  assert.equal(decodeEntities("Fish &amp; Chips"), "Fish & Chips");
  assert.equal(decodeEntities("GH&#8373;1,500"), "GH₵1,500");
  assert.equal(decodeEntities("&#x2018;hit-and-run&#x2019;"), "‘hit-and-run’");
  assert.equal(decodeEntities("MyJoyOnline &raquo; Feed"), "MyJoyOnline » Feed");
});

test("leaves unknown entities alone rather than mangling them", () => {
  assert.equal(decodeEntities("&notarealentity; &#999999999999;"), "&notarealentity; &#999999999999;");
});

test("unwraps CDATA", () => {
  assert.equal(unwrapCdata("<![CDATA[Ebenezer Afanyi Dadzie]]>"), "Ebenezer Afanyi Dadzie");
  assert.equal(unwrapCdata("plain"), "plain");
});

test("strips tags and keeps paragraph structure", () => {
  const html = "<p>First para.</p><p>Second <strong>para</strong>.</p>";
  assert.equal(htmlToText(html), "First para.\nSecond para.");
});

test("drops script and style content entirely", () => {
  const html = "<p>Real text.</p><script>var tracking = 1;</script><style>.x{color:red}</style>";
  assert.equal(htmlToText(html), "Real text.");
});

test("never leaves markup behind", () => {
  const html = '<div class="entry"><a href="https://x.test/?a=1&b=2">Link</a><br/>Tail<img src="x.jpg"></div>';
  const text = htmlToText(html);
  assert.ok(!text.includes("<"), `found markup in: ${text}`);
  assert.ok(!text.includes("href"), `found attribute in: ${text}`);
  assert.equal(text, "Link\nTail");
});

test("truncates on a word boundary", () => {
  assert.equal(truncateWords("one two three four", 100), "one two three four");
  assert.ok(truncateWords("one two three four five six seven", 20).endsWith("…"));
  assert.ok(!truncateWords("one two three four five six seven", 20).includes("  "));
});

test("handles feeds that escape their markup instead of using CDATA", () => {
  // Graphic's description field arrives like this.
  const escaped = "&lt;p&gt;The police service has named the officer.&lt;/p&gt;";
  assert.equal(htmlToText(escaped), "The police service has named the officer.");
});

test("does not mistake a less-than sign in prose for a tag", () => {
  assert.equal(htmlToText("<p>Inflation is 5 &lt; 10 percent.</p>"), "Inflation is 5 < 10 percent.");
  assert.equal(htmlToText("Growth &lt; 2%"), "Growth < 2%");
});

test("leaves double-escaped markup alone rather than decoding it twice", () => {
  assert.equal(htmlToText("&amp;lt;p&amp;gt;"), "&lt;p&gt;");
});
