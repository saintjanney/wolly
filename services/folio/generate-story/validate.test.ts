import test from "node:test";
import assert from "node:assert/strict";
import {
  extractForbiddenTerms, findViolations, parseStory, checkStructure, checkEnding,
  countWords, isTitleCase, stripDashes, hasDashes, MIN_WORDS, MAX_WORDS,
} from "./validate.ts";

// Real headline shapes from the six sources. Sentence case from MyJoyOnline,
// Citinewsroom and Graphic; Title Case from Peace FM.
const HEADLINES = [
  { title: "Ghana's image 'sinking over drug seizures' – Ntim Fordjour",
    summary: "The MP said the country's reputation was suffering after a series of seizures abroad." },
  { title: "Dr Nyaho-Tamakloe Chairs Hearts Of Oak IMC Following Julius Emunah's Resignation",
    summary: "The club named a new interim management committee this week." },
  { title: "Rwanda: Inside The Juvenile Prison Where Education Offers A Second Chance",
    summary: "From a distance the compound looks like any other prison, but that impression changes inside." },
  { title: "GPRTU opposes auctioning broken-down vehicles after 21 days",
    summary: "The union kicked against the proposal, saying members were not consulted." },
  { title: "U-20 WWC: Black Princesses beaten in opener",
    summary: "The team lost their first match of the tournament." },
];

test("detects Title Case headlines, where capitalisation carries no signal", () => {
  assert.equal(isTitleCase("Dr Nyaho-Tamakloe Chairs Hearts Of Oak IMC Following Julius Emunah's Resignation"), true);
  assert.equal(isTitleCase("Ghana's image 'sinking over drug seizures' – Ntim Fordjour"), false);
  assert.equal(isTitleCase("GPRTU opposes auctioning broken-down vehicles after 21 days"), false);
});

test("extracts real names, organisations and acronyms", () => {
  const terms = extractForbiddenTerms(HEADLINES);
  for (const expected of ["Ntim Fordjour", "Nyaho-Tamakloe", "GPRTU", "Black Princesses"]) {
    assert.ok(terms.some((t) => t === expected), `expected to find ${expected}`);
  }
});

test("always forbids the real country, its cities and its currency", () => {
  const terms = extractForbiddenTerms([]);
  for (const expected of ["Ghana", "Accra", "cedi", "NPP"]) {
    assert.ok(terms.includes(expected), `expected permanent term ${expected}`);
  }
});

test("does not turn a Title Case headline into a forbidden phrase", () => {
  // "Rwanda Inside The Juvenile Prison Where Education Offers A Second Chance"
  // is a headline, not a name. Keeping it would also ban ordinary nouns.
  const terms = extractForbiddenTerms(HEADLINES);
  assert.ok(!terms.some((t) => t.split(" ").length > 4), `over-long phrase: ${terms.find((t) => t.split(" ").length > 4)}`);
  assert.ok(!terms.includes("Juvenile"), "common noun from a Title Case headline");
  assert.ok(!terms.includes("Chance"), "common noun from a Title Case headline");
});

const story = (body: string) => ({ title: "The Indigo Hold", body, themes: ["a", "b", "c"] });

test("ordinary invented prose is not flagged", () => {
  const terms = extractForbiddenTerms(HEADLINES);
  const clean = `Kele wiped the sweat from his brow in the humming city of Zarabo.
    The black cloth lay folded on the bench. He had to push the cart uphill past the
    harbour, and the prison on the hill was quiet. A second chance, he thought.
    Kofi counted the coins twice. Education had promised more than this.`;
  assert.deepEqual(findViolations(story(clean), terms), []);
});

test("a common given name on its own is not identifying", () => {
  // "Kofi" appears in headlines constantly and is borne by millions. The
  // identifying unit is the full name, which is kept as a phrase.
  const terms = extractForbiddenTerms([
    { title: "Ghanaian Stephen Kofi Boamah wins award", summary: "He collected the prize." },
  ]);
  assert.deepEqual(findViolations(story("Kofi counted the coins twice."), terms), []);
  assert.ok(findViolations(story("He met Stephen Kofi Boamah at noon."), terms).length > 0);
});

test("real names are caught even when they open a sentence", () => {
  // This regressed once: an exemption for sentence-initial capitals let
  // "Mahama had promised..." through, which is the expensive direction.
  const terms = extractForbiddenTerms([
    { title: "Mahama pledges support as Karpowership cuts supply", summary: "The plant went offline." },
  ]);
  for (const body of ["Mahama had promised the money would come.", "Karpowership had cut the lights again."]) {
    assert.ok(findViolations(story(body), terms).length > 0, `missed: ${body}`);
  }
});

test("a capitalised common word is only flagged when used as a name", () => {
  const terms = extractForbiddenTerms(HEADLINES);
  assert.deepEqual(findViolations(story("She folded the black cloth."), terms), []);
  assert.ok(findViolations(story("He supported the Black Princesses last season."), terms).length > 0);
});

test("an invented name that embeds a real place is still a violation", () => {
  const terms = extractForbiddenTerms([]);
  assert.ok(findViolations(story("The buses to Tema-Nyanle ran late."), terms).length > 0);
});

test("parses JSON, tolerating the fences the prompt forbids", () => {
  const expected = { title: "T", body: "B", themes: ["x"] };
  assert.deepEqual(parseStory('{"title":"T","body":"B","themes":["x"]}'), expected);
  assert.deepEqual(parseStory('```json\n{"title":"T","body":"B","themes":["x"]}\n```'), expected);
  assert.deepEqual(parseStory('Here you go:\n{"title":"T","body":"B","themes":["x"]}'), expected);
  assert.throws(() => parseStory("not json at all"), /no JSON object/);
  assert.throws(() => parseStory('{"body":"B"}'), /no title/);
});

const BOUNDS = { min: MIN_WORDS, max: MAX_WORDS };

test("structure check enforces length, themes and plain text", () => {
  const words = (n: number) => "word ".repeat(n).trim();
  assert.deepEqual(checkStructure(story(words(750)), BOUNDS), []);
  assert.equal(checkStructure(story(words(MIN_WORDS - 1)), BOUNDS)[0].field, "body");
  // Over the target is a retry, not a rejection.
  const over = checkStructure(story(words(MAX_WORDS + 1)), BOUNDS);
  assert.equal(over[0].field, "body");
  assert.equal(over[0].soft, true);
  // A runaway is still fatal.
  const runaway = checkStructure(story(words(MAX_WORDS * 2)), BOUNDS);
  assert.equal(runaway[0].soft, undefined);
  assert.ok(checkStructure({ title: "T", body: words(750), themes: ["a"] }, BOUNDS)
    .some((p) => p.field === "themes"));
  assert.ok(checkStructure({ title: "T", body: `## Heading\n${words(750)}`, themes: ["a", "b", "c"] }, BOUNDS)
    .some((p) => p.detail === "contains markdown"));
});

test("bounds are per audience, so a 400 word children's story is not rejected", () => {
  const words = (n: number) => "word ".repeat(n).trim();
  assert.deepEqual(checkStructure(story(words(400)), { min: 250, max: 600 }), []);
  assert.ok(checkStructure(story(words(400)), { min: 600, max: 1200 }).length > 0);
});

test("em and en dashes are a structure failure", () => {
  const words = "word ".repeat(700).trim();
  assert.ok(checkStructure(story(`${words} he waited\u2014the bus never came.`), BOUNDS)
    .some((p) => p.detail === "contains an em or en dash"));
  assert.deepEqual(checkStructure(story(words), BOUNDS), []);
  assert.ok(hasDashes("a\u2014b"));
  assert.ok(hasDashes("a\u2013b"));
  assert.ok(!hasDashes("a-b"), "an ordinary hyphen is fine");
});

test("stripDashes leaves no dash behind, whatever the model sends", () => {
  const cases = [
    "motorbikes weaving\u2014snapped forward",
    "He waited \u2014 the bus never came.",
    "the years 1990\u20132000 were lean",
    "\u2014 leading dash",
  ];
  for (const input of cases) {
    const out = stripDashes(input);
    assert.ok(!hasDashes(out), `dash survived: ${out}`);
  }
  assert.equal(stripDashes("She paid 5\u201310 cedis"), "She paid 5 to 10 cedis");
});

test("the ending check is soft, so it never costs the day's story", () => {
  const bad = story("He shut the door. The city breathed, a rhythm of waiting and of promises.");
  const problems = checkEnding(bad);
  assert.equal(problems.length, 1);
  assert.equal(problems[0].soft, true);
});

test("counts words the way the length bounds assume", () => {
  assert.equal(countWords("one two three"), 3);
  assert.equal(countWords("  spaced \n out \t words "), 3);
});
