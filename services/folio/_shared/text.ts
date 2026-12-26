// HTML to plain text. PRD §8 rule 1: never store raw HTML. It is roughly 10x the
// size of the extracted text and fills the 500 MB free tier in weeks.
//
// Deliberately dependency-free: the processor only needs the plain text of news articles.

const NAMED_ENTITIES: Record<string, string> = {
  amp: "&", lt: "<", gt: ">", quot: '"', apos: "'", nbsp: " ",
  hellip: "…", mdash: "—", ndash: "–",
  lsquo: "‘", rsquo: "’", ldquo: "“", rdquo: "”",
  laquo: "«", raquo: "»", deg: "°", eacute: "é",
  pound: "£", euro: "€", cent: "¢", copy: "©",
  reg: "®", trade: "™", bull: "•", middot: "·",
};

export function decodeEntities(input: string): string {
  return input.replace(/&(#[0-9]+|#x[0-9a-f]+|[a-z][a-z0-9]*);/gi, (match, entity: string) => {
    if (entity[0] === "#") {
      const code = entity[1] === "x" || entity[1] === "X"
        ? parseInt(entity.slice(2), 16)
        : parseInt(entity.slice(1), 10);
      if (!Number.isFinite(code) || code <= 0 || code > 0x10ffff) return match;
      try {
        return String.fromCodePoint(code);
      } catch {
        return match;
      }
    }
    const named = NAMED_ENTITIES[entity.toLowerCase()];
    return named === undefined ? match : named;
  });
}

/** Strip a CDATA wrapper if present. Feed authors are inconsistent about it. */
export function unwrapCdata(input: string): string {
  const match = input.match(/^\s*<!\[CDATA\[([\s\S]*?)\]\]>\s*$/);
  return match ? match[1] : input;
}

export function htmlToText(html: string): string {
  let text = html;

  // Some feeds escape their markup instead of wrapping it in CDATA: Graphic
  // sends "&lt;p&gt;text&lt;/p&gt;". Without this, tag stripping runs against
  // text that contains no tags yet, the entities decode afterwards, and raw
  // markup lands in the database, which is exactly what PRD §8 rule 1 forbids.
  //
  // Only angle brackets that look like the start of a tag are unescaped, so a
  // legitimate "5 &lt; 10" is left for the normal entity pass and never gets
  // mistaken for markup.
  if (/&lt;\/?[a-z]/i.test(text)) {
    text = text.replace(/&lt;(\/?[a-z][a-z0-9]*)/gi, "<$1").replace(/&gt;/g, ">");
  }

  // Drop these wholesale, content included. Feeds carry tracking pixels and
  // embedded players we have no use for.
  text = text.replace(/<(script|style|noscript|iframe|svg)\b[^>]*>[\s\S]*?<\/\1>/gi, " ");
  text = text.replace(/<!--[\s\S]*?-->/g, " ");

  // Block-level elements become line breaks so words do not run together.
  text = text.replace(/<br\s*\/?>/gi, "\n");
  text = text.replace(
    /<\/?(?:p|div|li|ul|ol|h[1-6]|tr|td|th|table|blockquote|section|article|figure|figcaption|header|footer|aside|nav|pre|hr)\b[^>]*>/gi,
    "\n",
  );

  // Everything left is inline markup (<strong>, <a>, <em>, <span>). Remove it
  // without substituting a space, or "Second <strong>para</strong>." becomes
  // "Second para ." with a stray space before the full stop.
  text = text.replace(/<[^>]*>/g, "");

  text = decodeEntities(text);

  text = text.replace(/\r\n?/g, "\n");
  text = text.replace(/[^\S\n]+/g, " ");
  text = text.replace(/[ \t]*\n[ \t]*/g, "\n");
  text = text.replace(/\n{2,}/g, "\n");

  return text.trim();
}

/** First `max` characters on a word boundary, for summary fallbacks. */
export function truncateWords(text: string, max: number): string {
  if (text.length <= max) return text;
  const cut = text.slice(0, max);
  const lastSpace = cut.lastIndexOf(" ");
  return (lastSpace > max * 0.6 ? cut.slice(0, lastSpace) : cut).trimEnd() + "…";
}
