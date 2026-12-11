# Web Reader and Store foundation

The storefront (`apps/storefront`, port 3000) is Wolly’s consumer Web Reader surface. The first step establishes navigation, account entry and protected reading/store areas. The user explicitly selected the foundation before catalog and purchasing implementation.

## Original foundation (historical)

The initial foundation below records the earlier delivery. The current EPUB/PDF reading implementation is documented in the 2026-11-26 update below.

### Routes and account flow

- `/`: public Web Reader introduction, sign-in and account creation.
- `/register`, `/sign-in`: existing OTP API integration. Successful verification redirects to `/reader`; an already-authenticated visitor is redirected there too.
- `/reader`: authenticated My Library foundation and welcome using the verified account’s first name.
- `/reader/store`: authenticated Store foundation, intended to browse approved content, select editions/languages, and purchase eligible offers as later APIs arrive.

The reader header names the surface “Web Reader”; navigation exposes My Library and Store, and sign-out revokes the existing Go session before returning to sign-in with a full document navigation, clearing the reader’s client router state. Failed logout leaves the reader visible with a retryable error. No creator activation or staff permission follows from reader access.

The server verifies the HttpOnly session cookie through `GET /auth/session` before rendering the protected layout and again for each reader page request. Missing/revoked/expired authentication redirects to sign-in. Service failure displays a retry screen without treating an outage as a logout. Responses are not cached; React request caching only deduplicates the same request’s session lookup. Browser navigation uses a fixed allowlist for `next`: `/reader` or `/reader/store`. External and arbitrary destinations fall back to `/reader`. Sign-in URLs do not accept arbitrary redirects.

The UI and server adapter live under `src/features/reader`. They use the shared versioned account transport and server-side `WOLLY_API_ORIGIN`; no database access, bearer token storage or cross-app UI import is introduced. Native reader and Creator Hub behavior are unchanged.

## Availability and next steps

Library and Store show explicit preparation states; there are no seeded books, invented prices, fake purchases or sample ownership claims. The Store explains free content, paid lifetime access and paid-period subscription access. A title is free OR paid; paid titles may offer lifetime access, subscription access or both. Catalog, reading and commerce capabilities remain disabled. The current foundation does not render uploaded books, save reading progress, list a live catalog or process payments.

Next slices should implement the approved creator→staff review→customer journey behind canonical APIs: eligible published catalog/edition/offer discovery, own library and access grants, authorized EPUB/PDF/web_text reading and progress, then server-priced checkout/payment settlement and entitlement delivery. Store purchases belong inside Web Reader and populate the same library. Price, eligibility, ownership and access are server-authoritative. Follow the existing title/edition/language, commercial-policy and release plans; do not introduce separate Store copies of titles or purchases.

## Verification

Run storefront typecheck/build, contract drift and module boundaries. After the storefront production build, `WOLLY_SMOKE_WEB_APP=storefront node scripts/smoke-sign-in-ui.cjs` uses a controlled HTTP API fixture for browser registration/sign-in redirects, OTP recovery, session restoration, protected routes, Store navigation, failed/successful sign-out, server outage recovery, safe destinations and responsive overflow checks. Add `WOLLY_SMOKE_MODE=development` to verify the same flows with development bundles and explicit browser runtime/hydration-error checks. Both the browser proxy and server session guard use that fixture. The real PostgreSQL/email smoke remains `scripts/smoke-registration.py` for account wire integration.

Development output uses `.next-dev`; production builds/start use `.next`, so builds cannot overwrite a running development server’s chunks. Start storefront with `npm run dev --workspace @wolly/storefront`. No deployment is implied.


## EPUB/PDF reading room — 2026-11-26

`/reader/books/{deliveryId}` now opens a full-screen reading room with quiet book navigation, an EPUB contents panel, serif/sans typography, adjustable size/line spacing, paper/sepia/dark themes, percentage navigation and automatic position saving. Wide screens use a two-page EPUB spread; narrow screens reflow into one page. Library navigation remains outside the reading room. Arrow keys navigate the book while range/form controls retain their normal keyboard behavior.

The reader uses pinned EPUB.js with a patched XML parser and Mozilla PDF.js. Runtime engines are lazy-loaded in the browser. PDF workers, character maps, fonts and WASM assets are copied from the locked npm package by the storefront `predev`/`prebuild` script into ignored `public/reader-assets`; deploy that public directory with the Next application. No CDN or external book-resource request is needed.

The catalogue response declares `formats` and `defaultFormat` for each approved publication. The protected content endpoint accepts `?format=epub` or `?format=pdf`; omitted format remains PDF for compatibility. Library membership, account eligibility and publication visibility are checked for both. Source originals and draft derivatives are never exposed as approved editions.

DOCX/Markdown/TXT publishing already produces EPUB/PDF renditions. Direct EPUB uploads now produce a sanitized reflowable EPUB as well as the existing PDF preview, keeping supported text, chapter order and raster images. Direct PDFs retain their fixed pages and use an in-app canvas with page/zoom controls; fonts and original PDF colours are preserved. Existing approved publications with no EPUB rendition continue to open as PDF. Their frozen revisions are not silently rewritten; re-upload/review is required to add a newly generated EPUB edition.

The additive reading migration `002_epub_progress.sql` stores the active format, an EPUB CFI and bounded progression alongside the compatible PDF page field. EPUB CFIs preserve a text anchor across typography and viewport changes; PDF positions preserve page numbers. Saves serialize/coalesce in the client and retain optimistic version checks. Errors and conflicts are visible with retry/reload actions. Theme/font preferences are local browser preferences; content progress remains server-owned per reader profile and immutable publication revision.

Run `make migrate` before using the updated API. Restart the API/worker after building the converter. The real `scripts/smoke-publishing.py` journey now verifies native EPUB rendering, saved/reopened positions, contents, appearance controls, mobile layout, PDF canvas rendering and saved PDF pages in addition to publishing and authorization. Flutter wire models and native fixture checks cover the contract; the Flutter reading UI is not changed by this web work.

The [title/content extension](TITLE_CONTENTS.md) adds approved MP3/M4B audiobook versions. The Web Reader opens them in a single-track audio player with speed selection, authenticated byte ranges and saved playback seconds; ebook appearance controls remain specific to EPUB/PDF.
