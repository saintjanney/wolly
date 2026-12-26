// Folio reads only the public Wolly API. Render generated text as textContent.
const EDITIONS = [
  { id: "kids", label: "Children" },
  { id: "teens", label: "Teenagers" },
  { id: "adults", label: "Adults" },
];

const FICTION_NOTICE =
  "This is a work of fiction, written each morning from the previous day's " +
  "Ghanaian news headlines. The city, the characters and the events are " +
  "invented. No real person or organisation is depicted.";

/* Storage ------------------------------------------------------------------ */
// Every read and write is guarded: private windows and blocked site data throw.

function readStore(key) {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function writeStore(key, value) {
  try {
    localStorage.setItem(key, value);
  } catch {
    /* a remembered preference is a convenience, never a requirement */
  }
}

/** A random id for this browser, so one reader cannot like a story repeatedly. */
function visitorId() {
  let id = readStore("folio.visitor");
  if (!id) {
    id = (crypto.randomUUID?.() ?? `v${Date.now()}${Math.random().toString(36).slice(2)}`);
    writeStore("folio.visitor", id);
  }
  return id;
}

/* API ---------------------------------------------------------------------- */

async function request(path, options) {
  const response = await fetch(`/api/v1/folio/${path}`, options);
  if (!response.ok) throw new Error(`request failed (${response.status})`);
  return (await response.json()).data;
}

function sendLike(story) {
  return request("likes", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      storyDate: story.storyDate,
      audience: story.audience,
      visitor: visitorId(),
    }),
  });
}

/* Rendering ---------------------------------------------------------------- */

/** "13 September 2026". Parsed as UTC so the date never slips a day westward. */
function formatDate(isoDate) {
  const [year, month, day] = isoDate.split("-").map(Number);
  return new Date(Date.UTC(year, month - 1, day)).toLocaleDateString("en-GB", {
    day: "numeric", month: "long", year: "numeric", timeZone: "UTC",
  });
}

function show(id) {
  for (const el of document.querySelectorAll("[data-state]")) {
    el.hidden = el.dataset.state !== id;
  }
}

function fail(message) {
  const el = document.querySelector('[data-state="error"] .message');
  if (el) el.textContent = message;
  show("error");
}

function label(audience) {
  return (EDITIONS.find((e) => e.id === audience) || {}).label || audience;
}

/** Paragraphs as elements. textContent throughout: the body is model output. */
function renderBody(container, body) {
  container.replaceChildren();
  for (const chunk of body.split(/\n\s*\n/)) {
    const text = chunk.trim();
    if (!text) continue;
    const p = document.createElement("p");
    p.textContent = text;
    container.append(p);
  }
}

function renderList(list, items, className) {
  list.replaceChildren();
  for (const item of items || []) {
    const li = document.createElement("li");
    if (className) li.className = className;
    li.textContent = item;
    list.append(li);
  }
}

function renderLike(story) {
  const button = document.querySelector("[data-like]");
  const count = document.querySelector("[data-likecount]");
  if (!button || !count) return;

  const key = `folio.liked.${story.storyDate}.${story.audience}`;
  let liked = readStore(key) === "1";
  let total = story.likeCount || 0;

  const paint = () => {
    count.textContent = String(total);
    button.setAttribute("aria-pressed", liked ? "true" : "false");
    button.disabled = liked;
    button.title = liked ? "You liked this" : "Like this story";
  };
  paint();

  button.onclick = async () => {
    if (liked) return;
    // Optimistic: the reader gets feedback immediately, and a failure rolls back.
    liked = true;
    total += 1;
    paint();
    try {
      total = (await sendLike(story)).likeCount;
      story.likeCount = total;
      paint();
      writeStore(key, "1");
    } catch {
      liked = false;
      total -= 1;
      paint();
    }
  };
}

function renderStory(story, editionsAvailable, onSelect) {
  const nav = document.querySelector("[data-editions]");
  if (nav) {
    nav.replaceChildren();
    for (const edition of EDITIONS) {
      const button = document.createElement("button");
      button.type = "button";
      button.textContent = edition.label;
      button.setAttribute("role", "tab");
      const present = editionsAvailable.has(edition.id);
      button.setAttribute("aria-selected", edition.id === story.audience ? "true" : "false");
      button.disabled = !present;
      if (!present) button.title = "No edition for this day";
      else button.onclick = () => onSelect(edition.id);
      nav.append(button);
    }
  }

  document.querySelector("[data-title]").textContent = story.title;
  document.querySelector("[data-dateline]").textContent = formatDate(story.storyDate);
  document.querySelector("[data-readtime]").textContent =
    `${story.readingMinutes || 1} min read · ${label(story.audience)}`;

  renderBody(document.querySelector("[data-body]"), story.body);
  renderList(document.querySelector("[data-themes]"), story.themes);

  const sources = document.querySelector("[data-sources]");
  sources.textContent = (story.sourceNames && story.sourceNames.length)
    ? `Written from the day's headlines in ${listSentence(story.sourceNames)}.`
    : "";

  document.querySelector("[data-notice]").textContent = FICTION_NOTICE;
  renderLike(story);

  document.title = `${story.title} · folio`;
  show("story");
}

/** "A, B and C" rather than "A, B, C". */
function listSentence(items) {
  if (items.length === 1) return items[0];
  return `${items.slice(0, -1).join(", ")} and ${items[items.length - 1]}`;
}

/* Pages -------------------------------------------------------------------- */

function presentEditions(stories) {
  const byAudience = new Map(stories.map((s) => [s.audience, s]));
  const available = new Set(byAudience.keys());

  const preferred = readStore("folio.edition");
  const pick = (audience) => {
    const story = byAudience.get(audience);
    if (!story) return;
    writeStore("folio.edition", audience);
    renderStory(story, available, pick);
  };

  const first = (preferred && byAudience.has(preferred) ? preferred : null)
    ?? (byAudience.has("adults") ? "adults" : stories[0].audience);
  pick(first);
}

async function loadDay(filter) {
  try {
    /** @type {import("../../../../packages/api-client/src/generated").FolioStory[]} */
    const rows = await request("stories" + filter);
    if (!rows.length) return show("empty");
    presentEditions(rows);
  } catch (error) {
    fail(error.message);
  }
}

const loadLatest = () => loadDay("");

function loadByDate() {
  const date = (location.pathname.match(/\/story\/(\d{4}-\d{2}-\d{2})/) || [])[1];
  if (!date) return fail("That is not a valid story date.");
  return loadDay(`?date=${encodeURIComponent(date)}`);
}

async function loadArchive() {
  try {
    /** @type {import("../../../../packages/api-client/src/generated").FolioSummary[]} */
    const rows = await request("archive");
    if (!rows.length) return show("empty");

    const byDate = new Map();
    for (const row of rows) {
      if (!byDate.has(row.storyDate)) byDate.set(row.storyDate, []);
      byDate.get(row.storyDate).push(row);
    }

    const container = document.querySelector("[data-archive]");
    container.replaceChildren();

    for (const [date, stories] of byDate) {
      const day = document.createElement("section");
      day.className = "archive-day";

      const heading = document.createElement("span");
      heading.className = "entry-date";
      heading.textContent = formatDate(date);
      day.append(heading);

      const list = document.createElement("ul");
      list.className = "archive";

      const order = EDITIONS.map((e) => e.id);
      stories.sort((a, b) => order.indexOf(a.audience) - order.indexOf(b.audience));

      for (const story of stories) {
        const link = document.createElement("a");
        link.href = `/story/${story.storyDate}`;

        const meta = document.createElement("span");
        meta.className = "entry-meta";
        meta.textContent = `${label(story.audience)} · ${story.readingMinutes || 1} min`;

        const title = document.createElement("span");
        title.className = "entry-title";
        title.textContent = story.title;

        link.append(meta, title);

        if (story.themes && story.themes.length) {
          const themes = document.createElement("span");
          themes.className = "entry-themes";
          themes.textContent = story.themes.join(" · ");
          link.append(themes);
        }

        const li = document.createElement("li");
        li.append(link);
        list.append(li);
      }

      day.append(list);
      container.append(day);
    }
    show("archive");
  } catch (error) {
    fail(error.message);
  }
}

const PAGES = { latest: loadLatest, archive: loadArchive, story: loadByDate };
const page = document.body.dataset.page;
if (PAGES[page]) PAGES[page]();
