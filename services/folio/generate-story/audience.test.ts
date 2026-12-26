import test from "node:test";
import assert from "node:assert/strict";
import { AUDIENCES, SPECS, isAudience, filterForAudience, readingMinutes } from "./audience.ts";

// Real headlines from a single Ghanaian news day.
const DAY = [
  { title: "Central University law student Ivan Baidoo to be buried on Sept. 19", summary: "The funeral has been set." },
  { title: "Court hears details of how GH¢1,500 payment dispute led to murder of 80-year-old", summary: "The trial continues." },
  { title: "NACOC boss calls for cross-border action against drug trafficking", summary: "Cocaine seizures have risen." },
  { title: "Police interdict officer over death of 23-year-old law student", summary: "An investigation is under way." },
  { title: "GPL 2026/27: David Gyamfi hat-trick fires Ashantigold to historic first victory", summary: "Three goals in the second half." },
  { title: "300 children in Larteh screened for eye diseases", summary: "A free screening programme ran all week." },
  { title: "GPRTU opposes auctioning broken-down vehicles after 21 days", summary: "The union says members were not consulted." },
  { title: "Fruit juice excise duty removal to take effect October 1", summary: "Local manufacturers expect lower prices." },
];

test("every audience is a known id", () => {
  assert.deepEqual(AUDIENCES, ["kids", "teens", "adults"]);
  assert.ok(isAudience("kids"));
  assert.ok(!isAudience("toddlers"));
  assert.ok(!isAudience(null));
});

test("the kids' edition never sees death, crime or drugs", () => {
  const { kept } = filterForAudience(DAY, "kids");
  const text = kept.map((a) => `${a.title} ${a.summary}`).join(" ").toLowerCase();
  for (const forbidden of ["buried", "murder", "drug traffick", "death", "police"]) {
    assert.ok(!text.includes(forbidden), `"${forbidden}" reached the kids' edition`);
  }
});

test("it does keep sport and wholesome news, which is the point", () => {
  // Both were excluded by earlier, blunter patterns: "fires" matched fire and
  // "eye diseases" matched disease. Sport and health screening are exactly the
  // material a children's story wants.
  const { kept } = filterForAudience(DAY, "kids");
  const titles = kept.map((a) => a.title).join(" ");
  assert.ok(titles.includes("hat-trick"), "football was filtered out");
  assert.ok(titles.includes("eye diseases"), "a health screening story was filtered out");
  assert.ok(titles.includes("excise duty"), "ordinary business news was filtered out");
});

test("adults see everything; teens are spared only the graphic", () => {
  assert.equal(filterForAudience(DAY, "adults").kept.length, DAY.length);
  assert.equal(filterForAudience(DAY, "teens").kept.length, DAY.length);

  const graphic = [{ title: "Man jailed for defilement of minor", summary: "" }];
  assert.equal(filterForAudience(graphic, "teens").kept.length, 0);
  assert.equal(filterForAudience(graphic, "adults").kept.length, 1);
});

test("a summary can disqualify a gentle-looking headline", () => {
  const sneaky = [{ title: "Community meeting held in the north", summary: "Residents discussed the murder of a trader." }];
  assert.equal(filterForAudience(sneaky, "kids").kept.length, 0);
});

test("children are given a shorter story and a slower reading speed", () => {
  assert.ok(SPECS.kids.maxWords < SPECS.teens.maxWords);
  assert.ok(SPECS.teens.maxWords < SPECS.adults.maxWords);
  assert.ok(SPECS.kids.wordsPerMinute < SPECS.adults.wordsPerMinute);
  // The same 400 words is a longer read for a child.
  assert.ok(readingMinutes(400, "kids") > readingMinutes(400, "adults"));
  assert.equal(readingMinutes(10, "adults"), 1, "never rounds down to zero minutes");
});
