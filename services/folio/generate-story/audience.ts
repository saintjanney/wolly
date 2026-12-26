// Three editions a day. They differ in length, in register, and in what they
// are allowed to see.
//
// The corpus filter is a safety control, not a stylistic one. A Ghanaian news
// day routinely contains a hit-and-run death, a murder trial, cocaine seizures
// and a drowning. Asking a model to "let the day's dominant tensions drive plot
// and mood" and then to write for eight-year-olds is asking for trouble, and no
// amount of prompt wording makes it safe if the headline is in front of it. So
// the kids' edition never sees those headlines at all.

export type Audience = "kids" | "teens" | "adults";

export const AUDIENCES: Audience[] = ["kids", "teens", "adults"];

export function isAudience(value: string | null): value is Audience {
  return value !== null && (AUDIENCES as string[]).includes(value);
}

/**
 * Headlines the kids' edition must never see. Deliberately broad: a false
 * exclusion costs one headline out of forty, a false inclusion puts a murder in
 * a children's story.
 */
const KIDS_EXCLUDE = new RegExp([
  // Death and injury. "body" is narrowed: a governing body is not a corpse.
  "\\b(dead|death|deaths|dies|died|dying|killed|kills|killing|murder|murdered",
  "|manslaughter|homicide|corpse|burial|buried|funeral|mortuary|morgue",
  "|fatal|fatality|fatalities|casualt|injur|wounded|maimed|amputat)",
  "|\\bdead\\s+bod(y|ies)\\b|\\bbody\\s+(?:was|were)\\s+found\\b",
  // Violence and crime
  "|\\b(shot|shoot|shooting|gun|guns|gunman|armed|weapon|knife|stabb|assault",
  "|attack|attacked|violence|violent|riot|clash|clashes|beaten|beating|lynch",
  "|robbery|robbed|burglar|theft|stole|stolen|fraud|scam|defraud|launder",
  "|arrest|arrested|jail|jailed|prison|imprison|convict|sentenced|trial|court|charged",
  "|police|crime|criminal|suspect|kidnap|abduct|ransom|terror|militant|coup)",
  // Drugs, alcohol, tobacco
  "|\\b(cocaine|heroin|cannabis|marijuana|tramadol|narcotic|drug|drugs|traffick",
  "|smuggl|addict|alcohol|drunk|tobacco|cigarette|vape)",
  // Sexual content and abuse
  "|\\b(rape|raped|defile|defilement|abuse|abused|molest|harass",
  "|prostitut|pornograph|nude|sexual|sex)",
  // Disaster and serious illness. Bare "fire" and bare "disease" are out:
  // "hat-trick fires Ashantigold to victory" and "children screened for eye
  // diseases" are exactly the material this edition wants.
  "|\\b(disaster|flood|collaps|crash|crashed|accident|drown",
  "|explosion|blast|famine|epidemic|outbreak|cholera|cancer|hiv|aids",
  "|suicide|self\\s*harm|mental\\s+health|depress|starv|malnutri|orphan|widow)",
  "|\\bfire\\s+(?:outbreak|guts|gutted|razed|destroyed|broke\\s+out)\\b",
  "|\\b(?:caught|set)\\s+(?:on\\s+)?(?:fire|ablaze)\\b",
  // Political conflict. Deliberately no "resign" or "sack": a club changing
  // its manager is not a hazard, and those words cost a lot of sport.
  "|\\b(war|conflict|unrest|corrupt|bribe|scandal|impeach|embezzl|fraudulent)",
  "|\\b(?:workers?|nurses?|teachers?|doctors?|staff)\\s+strike\\b",
  "|\\bstrike\\s+action\\b|\\bon\\s+strike\\b|\\bprotest(?:ers?|ing|ed)?\\b",
  "|\\bdemonstrat(?:ion|ors)\\b",
].join(""), "i");

/** Teens can read about the world; they are spared only the graphic. */
const TEENS_EXCLUDE = new RegExp([
  "\\b(rape|raped|defile|defilement|molest|pornograph",
  "|mutilat|dismember|beheaded|decapitat|torture|lynch",
  "|suicide|self\\s*harm)",
].join(""), "i");

export interface AudienceSpec {
  id: Audience;
  label: string;
  /** Words. The model treats these as a target, not a contract; see validate.ts. */
  targetWords: number;
  minWords: number;
  maxWords: number;
  /** Reading speed used for the estimate shown to readers. */
  wordsPerMinute: number;
  /** Below this many usable headlines, skip the edition rather than reach. */
  minArticles: number;
  exclude: RegExp | null;
  /** Appended to the shared system prompt. */
  guidance: string;
}

export const SPECS: Record<Audience, AudienceSpec> = {
  kids: {
    id: "kids",
    label: "For children",
    targetWords: 400,
    minWords: 250,
    maxWords: 600,
    wordsPerMinute: 120,
    minArticles: 8,
    exclude: KIDS_EXCLUDE,
    guidance: `THIS EDITION IS FOR CHILDREN OF ABOUT SEVEN TO ELEVEN.

Aim for 400 words. Never fewer than 250 and never more than 600.

Write one clear problem and one clear solution. A child should be able to say afterwards what the character wanted and whether they got it.

Short sentences. Concrete, sensory words. Sounds, smells, colours, food, weather, animals. No irony, no ambiguity, no unreliable narration, no dream sequences.

The story must be warm. Something mildly goes wrong and is put right, or is made bearable by someone being kind or clever. A child may be worried in the middle. A child must not be frightened at the end.

Absolutely not permitted: death, injury, illness, crime, police, violence, weapons, theft, cruelty to animals, parents in danger, children alone in danger, hunger as suffering rather than as an afternoon of waiting for dinner.

Give the child in the story real agency: they notice something the adults missed, or they fix it themselves. Adults may help but must not solve it for them.

End on something happy, or at least settled and safe.`,
  },

  teens: {
    id: "teens",
    label: "For teenagers",
    targetWords: 700,
    minWords: 450,
    maxWords: 900,
    wordsPerMinute: 180,
    minArticles: 12,
    exclude: TEENS_EXCLUDE,
    guidance: `THIS EDITION IS FOR READERS OF ABOUT THIRTEEN TO SEVENTEEN.

Aim for 700 words. Never fewer than 450 and never more than 900.

Your protagonist is a teenager. Write them as a person, not as a lesson: they are funny, they are unfair sometimes, they notice the hypocrisy of adults, and they care enormously about things adults consider small.

Give them a real stake that is theirs, not their parents': a place they want, a person whose opinion matters, a thing they have been saving for, a reputation they are defending.

Let them be competent. Teenagers in fiction are too often acted upon. This one acts.

Dialogue should sound spoken. Contractions, interruptions, things left unsaid.

You may write about unfairness, money running out, institutions failing, and adults who disappoint. Do not write graphic violence, sexual content, self-harm, or substance use. Do not moralise, and do not resolve everything: an ending that is honest and a little unresolved is better than a tidy one.`,
  },

  adults: {
    id: "adults",
    label: "For adults",
    targetWords: 750,
    minWords: 600,
    maxWords: 1200,
    wordsPerMinute: 220,
    minArticles: 5,
    exclude: null,
    guidance: `THIS EDITION IS FOR ADULT READERS.

Aim for 750 words. Never fewer than 600 and never more than 950.

Write for someone who reads literary short fiction. Trust them: no explanation, no signposting, no moral. Ambiguity is welcome. So is restraint.

The subject matter may be as hard as the day is, provided it is handled with the seriousness it deserves rather than for effect.`,
  },
};

export interface FilterableArticle {
  title: string;
  summary?: string | null;
}

/**
 * Headlines this audience is allowed to see. Matching is against title and
 * summary together, because a gentle headline can carry a violent summary.
 */
export function filterForAudience<T extends FilterableArticle>(
  articles: T[],
  audience: Audience,
): { kept: T[]; excluded: number } {
  const spec = SPECS[audience];
  if (!spec.exclude) return { kept: articles, excluded: 0 };

  const kept = articles.filter(
    (article) => !spec.exclude!.test(`${article.title} ${article.summary ?? ""}`),
  );
  return { kept, excluded: articles.length - kept.length };
}

export function readingMinutes(words: number, audience: Audience): number {
  return Math.max(1, Math.round(words / SPECS[audience].wordsPerMinute));
}
