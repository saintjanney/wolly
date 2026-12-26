# Sources

Historical feed survey from the original Folio project. The active source settings live in Wolly’s `folio.sources` table and the schedule lives in the [Go worker](../../../backend/go/internal/folio/worker.go).

Milestone M1 deliverable. Every claim below was verified by direct HTTP request on
2026-09-12. Re-verify before trusting any of it after a site redesign.

**Headline finding: the PRD's source table was wrong for three of six outlets.**
Only two of the six serve a usable RSS feed. Two are JavaScript applications with no
feed at all, one has RSS disabled in favour of a REST API, and one (Graphic) needs
seven feed URLs rather than one.

| ID | Outlet | PRD guess | Actual strategy | Body available | Conditional requests |
|---|---|---|---|---|---|
| `myjoyonline` | MyJoyOnline | RSS | **RSS** | Full (`content:encoded`) | **Yes, 304 confirmed** |
| `citinewsroom` | Citinewsroom | RSS | **WordPress REST API** | Full (`content.rendered`) | No |
| `bft` | Business & Financial Times | RSS | **HTML scrape** | Needs article fetch | No |
| `graphic` | Graphic Online | RSS | **RSS, 7 category feeds** | Near-full in `description` | No |
| `peacefm` | Peace FM Online | Scrape (likely) | **JSON API** | Full via detail endpoint | No |
| `fourthestate` | The Fourth Estate | RSS | **Sitemap + article meta** | Needs article fetch | No |

---

## Cross-cutting findings

### A descriptive User-Agent is enough

Every source returns byte-identical content to
`folio/0.1 (+https://github.com/allenjanney/folio; daily news digest)` and to a
current Chrome UA string. There is no need to impersonate a browser anywhere, so the
PRD's politeness requirement costs us nothing. Keep the contact URL in the UA.

### Conditional requests barely help

PRD §6 assumes `If-Modified-Since` / `If-None-Match` "cuts bandwidth on both ends
substantially". Measured reality: **MyJoyOnline is the only source that emits an
`ETag` or `Last-Modified` at all**, and it correctly returns `304` on replay. The
other five emit neither header.

Still send conditional headers (they are free and correct), but do not count on them
in the bandwidth budget.

### Two sources need a second request per article

BFT and The Fourth Estate publish no body, no summary, and no reliable publish date
in their discovery documents. Both require fetching the article page and reading
`article:published_time` from its `<meta>` tags. BFT article pages are roughly
**280 KB each**. See "Budget impact" below, this changes the §8 arithmetic.

### robots.txt: all six are workable

No source blocks us. Two contain a `Disallow: /` that a naive grep would
misread:

- **graphic.com.gh** scopes `Disallow: /` to `ia_archiver` and `archive.org_bot`
  only. The `*` block allows everything except admin and system paths.
- **thefourthestategh.com** scopes `Disallow: /` to `GPTBot` and `CCBot`. See the
  note in that source's section.

`Crawl-delay: 10` on graphic.com.gh applies to `bingbot` only, not to `*`. We adopt
the PRD's 2-second floor regardless.

---

## `myjoyonline` (MyJoyOnline)

The best-behaved source in the set. Use it as the reference implementation for M2.

- **Strategy:** `rss`
- **Feed URL:** `https://www.myjoyonline.com/feed/`
- **Discovery:** declared in the homepage `<head>` as
  `<link rel="alternate" type="application/rss+xml">`. Standard WordPress.
- **Items per fetch:** 50
- **Body:** **full**. `<content:encoded>` carries the article (~2.2 KB of HTML in the
  sampled item). `<description>` is a ~370 char teaser; prefer `content:encoded`.
- **Date format:** RFC-822 in `<pubDate>`, e.g. `Sat, 12 Sep 2026 23:19:19 +0000`.
  Timezone offset always present.
- **Other fields:** `<dc:creator>` (author, CDATA-wrapped), `<category>` (section,
  CDATA-wrapped, may repeat).
- **Conditional requests:** `ETag` **and** `Last-Modified` both present.
  `If-None-Match` replay returns `304`. Verified.
- **Link shape:** `https://www.myjoyonline.com/{slug}/`. No query string, no `/amp`
  variant, trailing slash always present.
- **Canonicalisation:** strip `www.`, strip trailing slash. Nothing else needed.
- **robots.txt:** `Disallow: /wp-admin/` only. Sitemaps advertised.

## `citinewsroom` (Citinewsroom)

RSS is **disabled**. `https://citinewsroom.com/feed/` returns `200 text/html` and
redirects to the homepage; so does `/feed`, `/rss`, and the `www.` variant. There is
no `<link rel="alternate">` in the homepage head. Do not build an RSS adapter here.

The WordPress REST API is open and is a strictly better source than RSS would have
been.

- **Strategy:** `api` (WordPress REST)
- **Endpoint:** `https://citinewsroom.com/wp-json/wp/v2/posts`
- **Pagination:** `per_page` caps at **100**; `per_page=101` returns `400`.
  `X-WP-Total` / `X-WP-TotalPages` headers are **not** returned, so page until a
  short page comes back rather than trusting a total.
- **Incremental fetch:** `?after=2026-09-11T00:00:00` works and is the right way to
  poll. Returned 76 posts for a 24-hour window in the sample, which is a realistic
  daily volume for this outlet.
- **Field trimming:** `_fields=id,date_gmt,link,title,excerpt,content,categories`
  cuts the payload hard. The unfiltered response is ~8 KB per post because of
  `_links`, `acf` and `class_list`. **Always pass `_fields`.**
- **Body:** **full**, in `content.rendered` (~3.2 KB HTML sampled).
  `excerpt.rendered` is ~350 chars.
- **Date format:** `date_gmt` is ISO-8601 with **no timezone suffix**, e.g.
  `2026-09-12T21:49:14`. It is UTC despite the missing `Z`; append one before
  parsing. `date` is site-local, ignore it.
- **Other fields:** `author` (numeric id), `coauthors` (an array of numeric ids,
  not names). Neither resolves to anything useful without a second request, so
  `articles.author` stays null for this source.
- **Section comes from `class_list`, not `categories`.** WordPress emits
  `category-{slug}` entries in `class_list` for free, while `categories` is
  numeric ids. Measured over 60 posts: 42 carry a topical category
  (`general` 21, `politics` 12, `business` 5, `sports`, `opinion`, `education`,
  `health`, `regional-news`), and 18 carry only placement categories
  (`featured`, `slider`, `top-stories`). Live ingest lands at **74% section
  coverage**; the remaining quarter genuinely has no subject category and is
  stored as null rather than guessed.
- **The `_fields` list belongs in the adapter, not in `sources.config`.** It has
  to match the fields the mapper reads. A config copy drifted during M3 (it
  asked for `categories` while the mapper read `class_list`) and silently cost
  every row its section.
- **Conditional requests:** none. No `ETag`, no `Last-Modified`.
- **Link shape:** `https://www.citinewsroom.com/2026/09/{slug}/`. Note the API
  returns the `www.` host even though the apex serves the API.
- **Canonicalisation:** strip `www.`, strip trailing slash.
- **robots.txt:** `Allow: /`, nothing disallowed. `wp-json` is not restricted.

## `bft` (Business & Financial Times)

The hardest of the six. No feed exists, and the sitemaps are too stale to use.

- **Strategy:** `scrape`
- **No RSS:** `/feed`, `/feed/`, `/rss`, `/rss.xml`, `/atom.xml`, `/index.xml` all
  `404`. No `<link rel="alternate">`. The site is a Next.js app using React Server
  Components (`self.__next_f` payloads, no `__NEXT_DATA__`, no `buildId`).
- **Sitemaps are stale, do not use for discovery.**
  `sitemap.xml` indexes `/sitemaps/{core,articles-0,articles-1,articles-2}.xml`.
  Newest `lastmod` across all of them is **2026-08-20**, roughly three weeks behind
  at time of writing. `articles-0.xml` is bulk-stamped `2026-05-03T21:37:1x` across
  thousands of URLs, which is a migration timestamp rather than a publish date.
- **Discovery that does work:** the homepage `https://thebftonline.com/` renders 26
  clean `<a href="/article/{slug}">` links in server HTML. Section pages
  (`/markets`, `/video`, and the others listed in `/sitemaps/core.xml`) add more.
- **Per-article fetch is mandatory.** The article page carries:
  - `article:published_time`, ISO-8601 with milliseconds and `Z`, e.g.
    `2026-09-11T13:32:43.239Z`. This is fresh and correct.
  - `og:title`, `og:description`, `og:type=article`.
  - **No JSON-LD.** Do not write an `ld+json` parser for this source.
- **Cost warning:** article pages are **~280 KB**. Honour PRD §6's "do not fetch
  pages for articles you already have" strictly here, it is the difference between
  a viable adapter and a timeout.
- **`/api/` is disallowed by robots.txt.** The Next.js data routes are off limits
  even though they would be more convenient. Do not use them.
- **Link shape:** relative `/article/{slug}` in HTML; absolute is
  `https://thebftonline.com/article/{slug}`. No `www.`, no query, no `/amp`.
- **Canonicalisation:** resolve relative to the origin. Nothing else observed.

## `graphic` (Graphic Online)

RSS works, but not the way the PRD assumed. This is Joomla, and **the site-root feed
is empty**: `https://www.graphic.com.gh/?format=feed&type=rss` returns a valid RSS
document containing **zero `<item>` elements**. So does the `com_content&view=featured`
form. Only per-category feeds carry articles.

- **Strategy:** `rss`, **multiple feed URLs**
- **URL form:** `https://www.graphic.com.gh/{category}.feed?type=rss`.
  The equivalent `{category}.html?format=feed&type=rss` also works. Prefer the
  `.feed` form: **graphic.com.gh's own robots.txt advertises four of these URLs
  under `Sitemap:` entries**, which is about as clear a publisher sanction as you
  will get.
- **Category inventory** (verified, items per fetch and mean `<description>` length):

  | Category path | Items | Mean description |
  |---|---|---|
  | `news/politics` | 25 | 3,985 |
  | `news/general-news` | 20 | 4,008 |
  | `business/business-news` | 25 | 3,857 |
  | `sports` | 40 | 3,658 |
  | `entertainment` | 60 | 3,227 |
  | `news/education` | 25 | 3,196 |
  | `news` | 25 | **680** (truncated, avoid) |
  | `opinion` | — | `404`, does not exist |

- **Body:** near-full HTML inside `<description>`. There is no `content:encoded`.
  The bare `news` feed is the exception and is truncated to ~680 chars; use the
  specific categories instead.
- **Date format:** RFC-822 in `<pubDate>`, e.g. `Sat, 12 Sep 2026 16:21:49 +0000`.
- **Conditional requests:** none.
- **Link shape:** `https://www.graphic.com.gh/news/politics/{slug}.html`.
  **The `.html` suffix is part of the article identity, do not strip it.**
- **Canonicalisation:** strip `www.`, strip trailing slash, **keep `.html`**.
- **robots.txt notes:**
  - `Disallow: /general-news/` does **not** match our article URLs, which are
    `/news/general-news/...`. robots.txt path matching is prefix-from-root, so
    `/news/general-news/` is permitted. Worth re-reading if they reorganise.
  - `Crawl-delay: 10` is scoped to `bingbot`.
  - `Disallow: /` is scoped to `ia_archiver` and `archive.org_bot`.

**Schema consequence:** `sources.feed_url text` in PRD §5 cannot express seven feed
URLs. See "Schema consequences" below.

## `peacefm` (Peace FM Online)

The PRD guessed "scrape (likely)". It is better than that: there is a clean,
unauthenticated, explicitly-permitted JSON API. **Do not scrape the HTML site**, it
is a Nuxt application that renders its article lists client-side. The server HTML is
~425 KB of inline CSS with zero article links, and the Nuxt payload
(`/_payload.json`, `__NUXT_DATA__`) is empty. Fetching it without a browser gets you
nothing.

- **Strategy:** `api`
- **API host:** `https://articles-engine.peacefmonline.com`
- **robots.txt on the API host:** `User-agent: *` / `Disallow:` (empty value, which
  means allow everything). Explicitly permissive. The main site's robots.txt is a
  1-byte empty file.
- **List endpoint:**
  `/v1/articles?page=1&page_size=50&section_id={id}&category_id=`
  - Response: `{status, message, data: [...], meta: {...}}`
  - `meta` carries `current_page`, `last_page`, `per_page`, `total`, `next_page_url`.
    Total was **159,884** articles across 3,198 pages, so the archive is deep.
  - Item fields: `article_id`, `main_title`, `main_summary` (~230-330 chars),
    `slug`, `created_at`, `updated_at`, `section{section_id,section_name,...}`,
    `category{category_id,category_name,...}`, `posted_by`, `source`, `views`,
    `main_photo`.
- **Detail endpoint:** `/v1/articles/{article_id}` returns `main_description`, the
  **full HTML body** (~9.1 KB sampled), plus `article_url`. Note the path is
  `/v1/articles/{id}`; `/v1/article/{id}` is a `404`.
- **Sections** (`section_id`): 1 = Local News, 2, 3, 4, 5 and 7 are live and
  currently updated. **6 returns zero items. 8 is stale** (newest item 2020-10-16).
  Poll 1, 2, 3, 4, 5, 7 only.
- **Date format:** `created_at` is ISO-8601 with **six-digit microseconds** and `Z`,
  e.g. `2026-09-12T19:33:33.000000Z`. `Date.parse` handles it, but a strict
  RFC-3339 parser may not.
- **Conditional requests:** none.
- **Link shape, and the one real canonicalisation hazard in this project:** the same
  article is reachable at two different URLs, and the API and the site disagree:
  - Site anchors: `https://www.peacefmonline.com/article/{slug}`
  - API `article_url`: `https://peacefmonline.com/local/news/{slug}` (no `www.`,
    plus a section path segment)

  Both embed the same `{article_id}-{slug}`. **Canonicalise on `article_id`**, not on
  the URL, or you will store every Peace FM article twice. Recommended canonical
  form: `https://peacefmonline.com/article/{slug}`.

## `fourthestate` (The Fourth Estate)

No feed. `/feed` and `/wp-json/` both `404`; it is a Next.js app, not WordPress
(the homepage contains WordPress-looking asset strings, which is a false positive).

- **Strategy:** `sitemap` + per-article meta
- **Sitemap:** `https://thefourthestategh.com/sitemap.xml`, a flat `<urlset>` (not an
  index), **826 URLs**, 821 of which carry a `/YYYY/MM/` path segment. Every entry
  has a `lastmod`, but the newest equals the sitemap's own generation time, so
  `lastmod` reflects regeneration rather than publication. Use it for **discovery
  only**, take dates from the article page.
- **Per-article fetch required.** The article page carries `article:published_time`,
  e.g. `2026-09-02T05:00:00.000Z`. **No JSON-LD.**
- **Volume is low.** 826 total URLs for an investigative outlet that publishes a few
  pieces a week, against MyJoyOnline's 50 items in a single feed fetch. Polling this
  every 30 minutes is waste; see the cadence note below.
- **Conditional requests:** none, the sitemap has no `ETag`.
- **Link shape:** `https://thefourthestategh.com/2026/09/{slug}`. No `www.`, no
  query, no `/amp`.
- **robots.txt:** `*` gets `Allow: /`. Disallowed: `/admin`, `/wp-admin`, `/wp-json`,
  `/api/`, `/*.json$`, `/search`, `/connexion`, `/sso`. The `/*.json$` rule means
  the Next.js data routes are off limits, so HTML parsing is the only sanctioned
  path.

### Recorded decision: the GPTBot / CCBot signal

The Fourth Estate's robots.txt contains:

```
User-Agent: GPTBot
Disallow: /

User-Agent: CCBot
Disallow: /
```

folio is neither of those user-agents, does not train a model on the content, and
does not republish it. We therefore comply with the literal directive. But the
outlet has plainly signalled that it does not want its journalism feeding AI
systems, and folio's output is LLM-generated. That is close enough to the stated
objection to be worth recording rather than glossing.

**Decision (Allen, 2026-09-12): include the source, document the tension.**
Constraints that follow from that decision:

1. Use **headline and summary only** when building the story prompt. Do not pass
   Fourth Estate body text to the model.
2. Never republish their text. The frontend shows generated fiction only, and PRD §2
   already rules out reproducing article text for readers.
3. If they add a folio-specific or blanket `*` disallow, drop the source
   immediately. Re-read this robots.txt whenever the adapter starts failing.
4. Revisit if folio ever becomes public-facing at scale.

---

## Consequences for the PRD

### Schema consequences

PRD §5 gives `sources` a single `feed_url text`. That does not fit what we found:

- `graphic` needs **six** category feed URLs (seven minus the truncated `news` one).
- `peacefm` needs **six** `section_id` values against one base URL.
- `bft` needs a list of section pages to crawl, not a feed URL.
- `fourthestate` needs a sitemap URL.

Recommended change: keep `feed_url` for the single-URL cases and add

```sql
config jsonb not null default '{}'::jsonb
```

to `sources`, holding the per-source shape (category list, section ids, base URL).
This keeps adapter configuration in the database where `enabled` and
`consecutive_failures` already live, rather than hardcoding it in the processor.

Also worth adding, given the findings:

```sql
alter table sources add column strategy text not null
  check (strategy in ('rss', 'api', 'scrape', 'sitemap'));
```

The PRD's two-value check constraint (`'rss', 'scrape'`) does not describe reality.

### Budget impact (check against PRD §8)

The PRD's invocation math (6 sources x 48 runs/day = 8,640/month, under 2% of the
500,000 budget) still holds, and comfortably. Per-source invocations remain the
right call.

What changes is **wall-clock and CPU inside the BFT and Fourth Estate invocations**,
because both need one extra HTTP request per new article. Worst case for BFT is 26
new articles x 280 KB, which will not finish inside an edge function's ceiling.
Mitigations, in order of preference:

1. Enforce PRD §6's "do not fetch pages for articles you already have". At steady
   state with a 30-minute cadence this is a handful of articles per run, not 26.
2. Cap per-invocation article fetches (suggest 10) and let the next run pick up the
   rest. Ingestion is idempotent, so a partial run is not a lost run.
3. Store the title and URL from the discovery document first, then backfill
   `published_at` and `body`. A row with a null body is more useful than no row.

Database size is unaffected: we still store extracted text, never raw HTML, so PRD
§8's ~40 MB steady state stands.

### Cadence

A flat 30 minutes for all six is wrong in both directions:

| Source | Suggested cadence | Why |
|---|---|---|
| `myjoyonline` | 30 min | High volume, 304s make it nearly free |
| `citinewsroom` | 30 min | High volume (~76/day), `after=` makes it cheap |
| `peacefm` | 30 min | High volume, cheap JSON |
| `graphic` | 60 min | 6 feed fetches per run, no conditional requests |
| `bft` | 60 min | Expensive article fetches, no conditional requests |
| `fourthestate` | 6 hours | A few posts a week against 826 lifetime URLs |

This cuts monthly invocations further and is politer to the two sources that cannot
tell us "nothing changed".

### Dedupe

PRD §5's concern about GNA wire copy being republished across outlets is well
founded, and the near-duplicate title check it suggests is worth building. Two
specifics from this survey:

- Peace FM's `source` field names the original outlet when it republishes
  (`www.newtimes.co.rw` in the sampled item). That is a free, reliable
  syndication signal; store it.
- Peace FM's two URL forms for one article are the single most likely cause of
  duplicate rows. Canonicalise on `article_id` as described above.

---

## Reproducing this survey

The throwaway probe scripts are not committed (PRD M1: "no code beyond throwaway
scripts"). To re-verify a source, the checks that mattered were:

1. `GET /feed`, `/feed/`, `/rss`, `/rss.xml`, `/feed/rss`, `/index.xml`, `/atom.xml`
   and check the body starts with `<rss`, `<feed` or `rdf:RDF`. A `200` with
   `Content-Type: text/html` is a redirect to the homepage, not a feed.
2. Parse the homepage `<head>` for `<link rel="alternate" type="application/rss+xml">`.
3. `GET /sitemap.xml`, and **check `lastmod` freshness before trusting it** (this is
   what disqualified BFT's sitemaps).
4. `GET /robots.txt` and read it in full. Attribute every `Disallow: /` to its
   `User-agent` block before concluding anything.
5. If the HTML has no article links, load the page in a real browser and read
   `performance.getEntriesByType('resource')` for a JSON API on another host. This
   is how `articles-engine.peacefmonline.com` was found, and it did not appear in
   the JS bundle strings.
