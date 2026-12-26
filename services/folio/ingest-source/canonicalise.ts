// URL canonicalisation, then sha256 for the dedupe key.
//
// PRD §5: Ghanaian outlets republish GNA wire copy constantly, so dedupe quality
// decides whether the story prompt sees six perspectives or one press release six
// times.
//
// Source-specific rules found during M1 (docs/sources.md):
//   * graphic: the `.html` suffix is part of the article identity, keep it.
//   * peacefm: the site and its API expose the same article at two different
//     URLs. Adapters build the canonical form from article_id before calling in.

export interface CanonicaliseOptions {
  /** Query params that genuinely identify the article. Everything else is dropped. */
  keepParams?: string[];
}

export function canonicaliseUrl(input: string, options: CanonicaliseOptions = {}): string {
  const url = new URL(input.trim());

  // Scheme and host.
  url.protocol = "https:";
  url.hostname = url.hostname.toLowerCase().replace(/^www\./, "");
  url.port = "";
  url.hash = "";

  // Query: dropped entirely unless a param is explicitly load-bearing.
  const keep = options.keepParams ?? [];
  if (keep.length === 0) {
    url.search = "";
  } else {
    const kept = new URLSearchParams();
    for (const name of keep) {
      const value = url.searchParams.get(name);
      if (value !== null) kept.set(name, value);
    }
    const query = kept.toString();
    url.search = query ? `?${query}` : "";
  }

  // Path: collapse duplicate slashes, drop AMP variants, drop trailing slashes.
  let path = url.pathname.replace(/\/{2,}/g, "/");
  path = path.replace(/\/+$/, "");
  path = path.replace(/\/amp$/i, "");
  path = path.replace(/\/+$/, "");
  url.pathname = path === "" ? "/" : path;

  // URL serialises a bare origin as "https://host/"; drop that trailing slash too
  // so it hashes the same as any other path-less form.
  return url.toString().replace(/\/$/, "");
}

export async function sha256Hex(input: string): Promise<string> {
  const bytes = new TextEncoder().encode(input);
  const digest = await crypto.subtle.digest("SHA-256", bytes);
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, "0"))
    .join("");
}

/** Canonical URL plus its hash, which is what `articles` is keyed on. */
export async function canonicalKey(
  input: string,
  options?: CanonicaliseOptions,
): Promise<{ url: string; hash: string }> {
  const url = canonicaliseUrl(input, options);
  return { url, hash: await sha256Hex(url) };
}
