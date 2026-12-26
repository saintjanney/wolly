import { complete, type ChatMessage } from "../_shared/llm.ts";
import { PROMPT_VERSION, systemPrompt, buildUserPrompt, buildRetryInstruction } from "./prompt.ts";
import { type Audience, SPECS, isAudience, filterForAudience, readingMinutes } from "./audience.ts";
import { parseStory, checkStructure, checkEnding, extractForbiddenTerms, findViolations, countWords, stripDashes } from "./validate.ts";

/** PRD §7: at most 40 articles, at most 8 from any one source before filling. */
const MAX_ARTICLES = 40;
const PER_SOURCE_FIRST_PASS = 8;

interface ArticleRow {
  source_name: string;
  id: number;
  title: string;
  summary: string | null;
  section: string | null;
  source_id: string;
  published_at: string;
}

export async function generate(
  rows: ArticleRow[],
  storyDate: string,
  audience: Audience,
  provider: typeof complete = complete,
) {
  if (!isAudience(audience)) throw new Error("invalid audience");
  const spec = SPECS[audience];
  const { picked: allPicked, all } = selectArticles(rows);
  // The kids' edition never sees a murder trial. Filtering happens before the
  // prompt is built rather than inside it; see audience.ts for why.
  const { kept: articles, excluded } = filterForAudience(allPicked, audience);

  if (articles.length < spec.minArticles) {
    return { status: "skipped", found: articles.length, excluded };
  }

  // Extract from every article in the window, not just the 40 sent to the
  // model. More text means the "seen in lowercase, therefore a common word"
  // test is better informed, and names the model never saw cost nothing to
  // forbid.
  const { kept: forbiddenCorpus } = filterForAudience(all, audience);
  const forbidden = extractForbiddenTerms(forbiddenCorpus.length > 0 ? forbiddenCorpus : all);
  const promptArticles = articles.map((a) => ({
    title: a.title, summary: a.summary, source: a.source_id, section: a.section,
  }));

  const messages: ChatMessage[] = [
    { role: "system", content: systemPrompt(audience) },
    { role: "user", content: buildUserPrompt(promptArticles, storyDate, audience) },
  ];

  let accepted: Awaited<ReturnType<typeof attemptStory>> | null = null;
  // The best attempt so far: no real names, no fatal structure problem.
  let fallback: Awaited<ReturnType<typeof attemptStory>> | null = null;

  for (let attempt = 1; attempt <= 2; attempt++) {
    const result = await attemptStory(messages, forbidden, spec, provider);

    const hardProblems = result.problems.filter((p) => !p.soft);
    const publishable = result.story !== null &&
      result.violations.length === 0 &&
      hardProblems.length === 0;

    if (publishable && result.problems.length === 0) {
      accepted = result;
      break;
    }

    // Remember a usable attempt. Soft problems are craft, not correctness:
    // a long story or a weak ending is still a story, and dashes are stripped
    // before insert regardless.
    //
    // Without this the first attempt was discarded whenever the retry came
    // back worse, which happened: a clean 1,258 word story was thrown away
    // because the retry then used a real name. Retrying is worth doing;
    // losing what you already had is not.
    if (publishable && fallback === null) fallback = result;

    // On the last attempt, take the best thing we have.
    if (attempt === 2) {
      accepted = publishable ? result : fallback;
      break;
    }

    // One retry, naming the specific offenders. Far more effective than
    // restating the general rule.
    const reasons = [
      ...result.violations,
      ...result.problems.map((p) => `${p.field}: ${p.detail}`),
    ];
    // Rebuild rather than append. Resending the failed attempt costs ~2,000
    // tokens and pushes the second call past Groq's 8,000 tokens-per-minute
    // ceiling, so the retry fails as a rate limit rather than on its merits.
    messages.length = 2;
    messages.push({
      role: "user",
      content: result.violations.length > 0
        ? buildRetryInstruction(result.violations)
        : `Your previous attempt was unusable: ${reasons.join("; ")}. Write it again, obeying every constraint. Return JSON only.`,
    });
  }

  if (!accepted) return { status: "rejected", found: articles.length };

  // Strip dashes unconditionally. The prompt forbids them and the structure
  // check rejects them, but this makes it impossible for one to reach a
  // reader even if both attempts produce one.
  const title = stripDashes(accepted.story!.title);
  const body = stripDashes(accepted.story!.body);
  const words = countWords(body);
  const minutes = readingMinutes(words, audience);

  const sourceNames = [...new Set(articles.map(a => a.source_name))].sort();
  return {
    status: "ok",
    found: articles.length,
    story: {
      audience,
      title,
      body,
      themes: accepted.story!.themes,
      source_article_ids: articles.map((a) => a.id),
      source_names: sourceNames,
      word_count: words,
      reading_minutes: minutes,
      model: `${accepted.completion.provider}/${accepted.completion.model}`,
      prompt_version: PROMPT_VERSION,
      token_usage: accepted.completion.usage,
    },
  };
}

async function attemptStory(
  messages: ChatMessage[],
  forbidden: string[],
  spec: { minWords: number; maxWords: number },
  provider: typeof complete,
) {
  const completion = await provider({ messages, temperature: 0.9, maxTokens: 8192, jsonMode: true });
  try {
    const story = parseStory(completion.text);
    return {
      completion, story,
      problems: [...checkStructure(story, { min: spec.minWords, max: spec.maxWords }), ...checkEnding(story)],
      violations: findViolations(story, forbidden),
      parseError: null as string | null,
    };
  } catch (error) {
    return {
      completion, story: null,
      problems: [{ soft: false, field: "json", detail: (error as Error).message }],
      violations: [] as string[],
      parseError: (error as Error).message,
    };
  }
}

function selectArticles(rows: ArticleRow[]) {
  const bySource = new Map<string, ArticleRow[]>();
  for (const row of rows) {
    const list = bySource.get(row.source_id) ?? [];
    list.push(row);
    bySource.set(row.source_id, list);
  }

  const picked: ArticleRow[] = [];
  const taken = new Set<number>();

  // Round-robin the first pass so every source is represented before any is topped up.
  for (let i = 0; i < PER_SOURCE_FIRST_PASS && picked.length < MAX_ARTICLES; i++) {
    for (const list of bySource.values()) {
      if (picked.length >= MAX_ARTICLES) break;
      const row = list[i];
      if (row && !taken.has(row.id)) { picked.push(row); taken.add(row.id); }
    }
  }
  for (const row of rows) {
    if (picked.length >= MAX_ARTICLES) break;
    if (!taken.has(row.id)) { picked.push(row); taken.add(row.id); }
  }

  return { picked, all: rows };
}
