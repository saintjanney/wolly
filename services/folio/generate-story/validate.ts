// Post-generation validation (PRD §7).
//
// The model is told not to use real names. This checks whether it listened,
// because "the model was instructed not to" is not a defence.
//
// The hard part is that the sources disagree about capitalisation. MyJoyOnline
// and Citinewsroom write sentence-case headlines, where a capital mid-sentence
// is a genuine signal. Peace FM writes Title Case, where every word is
// capitalised and the signal is gone. Treating Title Case headlines naively
// makes "Juvenile Prison" and "Second Chance" look like proper nouns, and the
// validator then rejects every story forever.
//
// So capitalisation alone is not trusted. A capitalised word only counts as a
// name if it is not a common word, and "common" is decided from the day's own
// corpus: any word seen in lowercase anywhere in the summaries is a common
// word. "prison" and "education" appear lowercase somewhere; "Fordjour" never
// does.

export interface Story {
  title: string;
  body: string;
  themes: string[];
}

export const MIN_WORDS = 600;
// DEVIATION from PRD §7, which asks for 600-900.
//
// Neither model on Groq's free tier honours a word count. Measured across six
// generations with the limit stated three ways: 788, 954, 962, 997, 1021, 1124.
// gpt-oss-20b was tried specifically for compliance and was no better.
//
// Rejecting a finished, clean story for being 950 words rather than 900 is the
// wrong trade: PRD §13 lists story length as an open guess to revisit after
// reading real output, while §7's other checks (valid JSON, a title, no real
// names) are correctness. So the prompt still asks for ~750, and this bound
// exists to catch a runaway rather than to enforce a style preference.
// Tighten it once a week of output has been read.
export const MAX_WORDS = 1200;

/**
 * Terms that must never appear regardless of the day's headlines. The PRD asks
 * for an invented West African city, so the real country, its cities, its
 * currency and its parties are all off limits even on a day none are mentioned.
 */
const ALWAYS_FORBIDDEN = [
  "Ghana", "Ghanaian", "Ghanaians", "Gold Coast",
  "Accra", "Kumasi", "Tamale", "Takoradi", "Tema", "Sekondi", "Cape Coast",
  "Ashanti", "Volta", "Kotoka", "Jubilee House", "Osu", "Achimota",
  "cedi", "cedis", "pesewa", "GHS", "GHC",
  "NPP", "NDC", "CPP", "GNA",
];

/** Function words and headline vocabulary that carry no identifying weight. */
const STOPWORDS = new Set(`
a an the and or but nor for yet so as at by from in into of off on onto out over to up with
about after against along amid among around before behind below beneath beside between beyond
during except inside near since through throughout toward towards under until upon within without
is are was were be been being am do does did doing have has had having will would shall should
can could may might must not no nor only own same than then there here when where why how all
any both each few more most other some such that this these those it its his her their our your my
he she they we you i him them us me who whom whose what which
after new old first last next previous top best worst big small high low long short
say says said saying tell tells told speak speaks spoke call calls called
report reports reported reporting news update updates latest breaking exclusive live video photos
minister ministry president vice chief executive director general secretary chairman chairperson
government parliament committee commission authority council board agency department office
police court judge justice lawyer case trial hearing verdict appeal
year years month months week weeks day days today yesterday tomorrow morning night
million billion thousand percent per cent
man woman men women boy girl child children student students teacher teachers worker workers
people person group team member members family families community communities
city town village district region national local international regional
company companies bank banks market markets business businesses firm firms
school schools hospital hospitals church mosque road roads water power energy
one two three four five six seven eight nine ten
chance chances quiet quietly silence silent continuity constitution constitutional
university universities college institute institution institutional foundation foundations
agriculture agricultural farm farms farmer farmers produce harvest crop crops
ambassador ambassadors executive executives director directors manager managers
organisation organisations organization organizations association associations union unions
christian christians muslim muslims church churches pastor bishop imam
innovator innovators entrepreneur entrepreneurs investor investors taxpayer taxpayers
princess princesses king queen chief chiefs elder elders youth
legend legends star stars winner winners champion champions
image images money cash fund funds budget revenue tax taxes duty tariff
health care hospital clinic doctor doctors nurse nurses patient patients
law laws legal illegal crime criminal arrest arrested suspect suspects prison prisons
juvenile education educational teacher lesson exam exams result results
project projects programme programmes plan plans policy policies reform reforms
service services sector sectors industry industries trade traders trader market
second third fourth fifth final finals league cup match matches goal goals
drug drugs seizure seizures alcohol tobacco
resignation resign appointment appointed election elections vote votes voter voters
party parties campaign campaigns candidate candidates primary primaries
support supports supported oppose opposes opposed demand demands warn warns warned
launch launches launched open opens opened close closes closed
increase increases decrease decreases rise rises fall falls drop drops
death dies died dead killed kill funeral burial grave
fire flood rain rains drought heat cold weather season
road roads bridge bridges building buildings house houses land lands
phone phones internet digital technology data online
january february march april may june july august september october november december
monday tuesday wednesday thursday friday saturday sunday
healthcare solution solutions municipal metropolitan assembly assemblies district districts
examine examining examined student students basic senior junior primary secondary
former current acting deputy assistant regional national governor mayor
sport sports football soccer team teams club clubs league coach coaches player players
award awards prize prizes winner ceremony festival fair fairs
north south east west central northern southern eastern western upper lower middle
poor rich wealthy cheap costly free paid unpaid young younger older elderly
cathedral temple shrine mosque chapel monument memorial palace castle tower
good bad better worse great small large huge tiny real true false right wrong
public private national general special common ordinary major minor
committed commitment promise promises pledge pledges deal deals agreement
image reputation legacy future past present history story stories
push pushes pushed pull drag carry carries hold holds keep keeps
black white red green blue brown grey gray golden silver
kofi kwame kwesi kwaku yaw kojo kobby kwabena ama abena akosua adwoa afua yaa esi akua
asylum cabinet category computer embassy exit foreign harbour kidney lady
managing minerals scrap society systemic truck trucks goodnews habitat
minerals mineral harbour harbours society societies exits categories
amina fatima ibrahim musa aisha mariam
`.trim().split(/\s+/));

const CONNECTORS = new Set(["of", "the", "and", "for", "in", "de", "van", "al", "bin"]);

export interface ForbiddenSource {
  title: string;
  summary?: string | null;
}

/**
 * Candidate proper nouns from the day's headlines, plus the permanent list.
 */
/**
 * True when a headline is Title Case, where capitalisation carries no signal.
 * Peace FM writes every headline this way; MyJoyOnline, Citinewsroom and
 * Graphic write sentence case, where a mid-sentence capital means something.
 */
export function isTitleCase(title: string): boolean {
  const words = title.split(/\s+/).filter((w) => /^[A-Za-z]/.test(w));
  if (words.length < 4) return false;
  const capitalised = words.filter((w) => /^[A-Z]/.test(w)).length;
  return capitalised / words.length > 0.6;
}

/** A token that looks like a name whatever the surrounding casing: an acronym,
 *  or a hyphenated compound with capitals on both sides (Nyaho-Tamakloe). */
function isStructurallyNameLike(token: string): boolean {
  if (/^[A-Z]{2,6}$/.test(token)) return true;
  if (/^[A-Z][a-z]+-[A-Z][a-z]+/.test(token)) return true;
  return false;
}

/**
 * Candidate proper nouns from the day's headlines, plus the permanent list.
 */
export function extractForbiddenTerms(articles: ForbiddenSource[]): string[] {
  // Words observed in lowercase anywhere today. These are common words, no
  // matter how they appear in a Title Case headline.
  const seenLowercase = new Set<string>();
  for (const article of articles) {
    for (const match of (article.summary ?? "").matchAll(/\b[a-z][a-z'-]{2,}\b/g)) {
      seenLowercase.add(match[0].toLowerCase());
    }
  }

  const isCommon = (word: string): boolean => {
    const lower = word.toLowerCase().replace(/['‘’ʼ].*$/, "");
    return STOPWORDS.has(lower) || seenLowercase.has(lower);
  };

  const terms = new Set<string>(ALWAYS_FORBIDDEN);

  for (const article of articles) {
    const title = article.title ?? "";
    const titleCase = isTitleCase(title);

    const tokens = title.split(/[^A-Za-z0-9'’.-]+/).filter(Boolean);
    let run: string[] = [];

    const flush = () => {
      while (run.length && CONNECTORS.has(run[0].toLowerCase())) run.shift();
      while (run.length && CONNECTORS.has(run[run.length - 1].toLowerCase())) run.pop();
      if (run.length === 0) return;

      const distinctive = run.filter(
        (word) => !isCommon(word) && !CONNECTORS.has(word.toLowerCase()),
      );

      if (distinctive.length > 0) {
        // In Title Case every word is capitalised, so a long run is just the
        // headline, not a name. Keep only short runs carrying at least two
        // distinctive words: that admits "Ghanaian Stephen Kofi Boamah" (whose
        // middle name is a stoplisted common given name) while still rejecting
        // "Rwanda Inside The Juvenile Prison Where Education Offers A Second
        // Chance". Requiring every word to be distinctive was tried and let
        // real people's full names through.
        const runIsName = titleCase
          ? run.length <= 4 && distinctive.length >= 2
          : run.length > 1;
        if (runIsName && run.length > 1) {
          terms.add(run.join(" "));
          // Also take adjacent pairs. A real entity whose parts are both common
          // words ("Black Princesses", "Premier League") survives individual
          // stoplisting only as a phrase, and phrases are matched as phrases.
          for (let i = 0; i + 1 < run.length; i++) {
            const pair = `${run[i]} ${run[i + 1]}`;
            if (!CONNECTORS.has(run[i].toLowerCase()) && !CONNECTORS.has(run[i + 1].toLowerCase())) {
              terms.add(pair);
            }
          }
        }

        for (const word of distinctive) {
          if (word.length < 3) continue;
          // "I'm", "Don't", "We've": headline fragments, never names.
          if (/^[A-Za-z]{1,3}['‘’ʼ](m|s|t|d|ll|ve|re)$/i.test(word)) continue;
          // Single words are only trusted from sentence-case headlines, where a
          // capital is a real signal. From Title Case, take only tokens whose
          // own shape marks them as names.
          if (!titleCase || isStructurallyNameLike(word)) terms.add(word);
        }
      }
      run = [];
    };

    for (const raw of tokens) {
      const token = raw.replace(/^[^A-Za-z0-9]+|[^A-Za-z0-9'’]+$/g, "");
      if (!token) { flush(); continue; }
      const capitalised = /^[A-Z]/.test(token);
      if (capitalised || (run.length > 0 && CONNECTORS.has(token.toLowerCase()))) {
        run.push(token);
      } else {
        flush();
      }
    }
    flush();
  }

  // Longest first so a violation is reported as the fullest phrase that matched.
  return Array.from(terms).sort((a, b) => b.length - a.length);
}

/**
 * Forbidden terms actually present in the story.
 *
 * Matching rules differ by term type, and the difference matters:
 *
 *  - Permanent terms (Ghana, Accra, cedi) and multi-word names (Ntim Fordjour)
 *    match case-insensitively. There is no innocent use of those.
 *  - A single word lifted from a headline matches only when capitalised.
 *    "Black Princesses" is a real team, but banning the word "black" outright
 *    would reject any story containing black cloth.
 *
 * There is deliberately no exemption for a capital at the start of a sentence.
 * It was tried and it let "Mahama had promised..." and "Karpowership had cut
 * the lights" through, which is the direction that actually costs something.
 * The asymmetry is the point: a false positive costs one retry, in which the
 * model is simply told to avoid that word and writes around it. A false
 * negative puts a real person's name in invented events.
 */
export function findViolations(story: Story, terms: string[]): string[] {
  const haystack = `${story.title}\n${story.body}`;
  const permanent = new Set(ALWAYS_FORBIDDEN.map((t) => t.toLowerCase()));
  const hits: string[] = [];
  const covered: string[] = [];

  for (const term of terms) {
    const caseInsensitive = permanent.has(term.toLowerCase()) || term.includes(" ");
    if (!containsTerm(haystack, term, caseInsensitive)) continue;
    if (covered.some((seen) => seen.toLowerCase().includes(term.toLowerCase()))) continue;
    hits.push(term);
    covered.push(term);
  }
  return hits;
}

function containsTerm(haystack: string, term: string, caseInsensitive: boolean): boolean {
  const escaped = term.replace(/[.*+?^${}()|[\]\\]/g, "\\$&").replace(/\s+/g, "\\s+");
  // Trailing boundary allows possessives and plurals: Fordjour's, Ashantis.
  return new RegExp(
    `(^|[^A-Za-z0-9])${escaped}(?![A-Za-z0-9])`,
    caseInsensitive ? "i" : "",
  ).test(haystack);
}

export function countWords(text: string): number {
  return text.trim().split(/\s+/).filter(Boolean).length;
}

/** Parse the model's reply. Tolerates fences despite the prompt forbidding them. */
export function parseStory(raw: string): Story {
  let text = raw.trim();

  const fenced = text.match(/^```(?:json)?\s*([\s\S]*?)\s*```$/);
  if (fenced) text = fenced[1].trim();

  if (!text.startsWith("{")) {
    const start = text.indexOf("{");
    const end = text.lastIndexOf("}");
    if (start === -1 || end <= start) throw new Error("response contained no JSON object");
    text = text.slice(start, end + 1);
  }

  let parsed: unknown;
  try {
    parsed = JSON.parse(text);
  } catch (error) {
    throw new Error(`response was not valid JSON: ${(error as Error).message}`);
  }

  const record = parsed as Record<string, unknown>;
  const title = typeof record.title === "string" ? record.title.trim() : "";
  const body = typeof record.body === "string" ? record.body.trim() : "";
  const themes = Array.isArray(record.themes)
    ? record.themes.filter((t): t is string => typeof t === "string").map((t) => t.trim()).filter(Boolean)
    : [];

  if (!title) throw new Error("story has no title");
  if (!body) throw new Error("story has no body");

  return { title, body, themes };
}

export interface StructureProblem {
  field: string;
  detail: string;
  /** Craft, not correctness: worth a retry, never worth losing the day over. */
  soft?: boolean;
}

/**
 * Remove em and en dashes.
 *
 * The prompt forbids them and the structure check rejects them, but this runs
 * before insert regardless, so a dash can never reach a reader even if both
 * attempts produce one. Deterministic, and applied to the title too.
 */
export function stripDashes(text: string): string {
  return text
    // Non-breaking hyphen and figure dash are hyphens, not pauses. The model
    // emits them constantly ("red\u2011clay", "thank\u2011you"). Normalise
    // rather than replace, or "red-clay" becomes "red, clay".
    .replace(/[\u2010\u2011\u2012]/g, "-")
    // Horizontal bar is used as a dash.
    .replace(/\u2015/g, "\u2014")
    // Ranges read as words rather than as a comma: "1990-2000", "5-10 years".
    .replace(/(\d)\s*[\u2014\u2013]\s*(\d)/g, "$1 to $2")
    // Everything else is a pause, which is what a comma is for.
    .replace(/\s*[\u2014\u2013]\s*/g, ", ")
    // Tidy the seams.
    .replace(/,\s*,+/g, ",")
    .replace(/\s+([.,;:!?])/g, "$1")
    .replace(/^\s*,\s*/gm, "")
    .replace(/[ \t]{2,}/g, " ")
    .trim();
}

export function hasDashes(text: string): boolean {
  return /[\u2013\u2014\u2015]/.test(text);
}

/** Any non-ASCII dash or hyphen, including the ones that are merely unusual. */
export function hasExoticHyphens(text: string): boolean {
  return /[\u2010\u2011\u2012\u2013\u2014\u2015]/.test(text);
}

/**
 * Abstractions the model reaches for when it pulls back from the scene to tell
 * you what the story meant. Concrete nouns are fine; these are not, in the
 * final sentence.
 */
const CLOSING_ABSTRACTIONS = [
  "rhythm", "promise", "promises", "mercy", "hope", "weight", "silence",
  "breath", "heartbeat", "pulse", "beat", "spirit", "soul", "tomorrow",
  "future", "destiny", "fate", "burden", "legacy", "echo", "echoes",
  "resilience", "dignity", "endurance", "memory", "memories",
];

/** "The city breathed." The place as a feeling agent is the tell. */
const PLACE_AS_AGENT =
  /\b(the\s+(?:city|town|street|market|night|day|world))\s+(?:breathed|sighed|exhaled|hummed|pulsed|waited|held|remembered|dreamed|slept|stirred|watched)/i;

/**
 * The closing move this model cannot stop making: a final sentence that widens
 * out from the scene and names the mood.
 *
 * Observed across generations. These two were flagged:
 *   "The city breathed, a rhythm of waiting and working, of curfews and
 *    repairs, of promises whispered in the heat..."
 *   "...the rhythm of her steps matching the beat of the city, a small mercy
 *    tucked in the pocket of a boy, a promise of tomorrow lingering behind her."
 * This one was not, and should not be:
 *   "Adu waited, the cool night air whispering through the cracked window, his
 *    hand hovering over the sandals as if deciding whether to lift them."
 *
 * The difference is not length or syntax, which all three share. It is whether
 * the closing image is something a character could touch.
 */
export function checkEnding(story: Story): StructureProblem[] {
  const paragraphs = story.body.split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean);
  const finalParagraph = paragraphs[paragraphs.length - 1] ?? "";
  const sentences = finalParagraph.split(/(?<=[.!?])\s+/).filter(Boolean);
  const last = sentences[sentences.length - 1] ?? "";
  if (!last) return [];

  const words = last.split(/\s+/).filter(Boolean);
  const lower = last.toLowerCase();
  const abstractions = CLOSING_ABSTRACTIONS.filter(
    (word) => new RegExp(`\\b${word}\\b`).test(lower),
  );

  const reasons: string[] = [];
  if (PLACE_AS_AGENT.test(last)) reasons.push("closes on the setting as a feeling agent");
  if (abstractions.length >= 2) reasons.push(`closes on abstractions (${abstractions.join(", ")})`);
  if (words.length > 32) reasons.push(`final sentence runs to ${words.length} words`);

  return reasons.length === 0
    ? []
    : [{ field: "ending", detail: reasons.join("; "), soft: true }];
}

/** Shape checks that are independent of the forbidden-term pass. */
export interface WordBounds {
  min: number;
  max: number;
}

export function checkStructure(story: Story, bounds: WordBounds): StructureProblem[] {
  const problems: StructureProblem[] = [];
  const words = countWords(story.body);

  // Too short is a failure: the model did not write a story. Too long is a
  // style miss, and these models simply do not honour a word count (measured
  // across many generations: 788, 954, 962, 997, 1005, 1021, 1103, 1124 when
  // asked for 750). Treating overshoot as fatal means losing editions rather
  // than publishing slightly long ones, so it gets a retry and is then
  // accepted. A runaway past half again the target is still fatal.
  const runaway = Math.round(bounds.max * 1.5);
  if (words < bounds.min) {
    problems.push({ field: "body", detail: `${words} words, minimum ${bounds.min}` });
  } else if (words > runaway) {
    problems.push({ field: "body", detail: `${words} words, runaway past ${runaway}` });
  } else if (words > bounds.max) {
    problems.push({ field: "body", detail: `${words} words, over the ${bounds.max} target`, soft: true });
  }
  // Soft: stripDashes() runs before insert and removes these unconditionally,
  // so one can never reach a reader. Flagging it is worth a nudge on the first
  // attempt, but spending the retry on a problem already solved mechanically
  // means rejecting stories that were fine.
  if (hasDashes(`${story.title}\n${story.body}`)) {
    problems.push({ field: "body", detail: "contains an em or en dash", soft: true });
  }
  if (story.themes.length < 3) problems.push({ field: "themes", detail: `${story.themes.length}, minimum 3` });
  if (story.title.length > 120) problems.push({ field: "title", detail: `${story.title.length} chars, maximum 120` });
  if (/^#|\*\*|^\s*[-*]\s/m.test(story.body)) problems.push({ field: "body", detail: "contains markdown" });

  return problems;
}
