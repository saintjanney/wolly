# Web Reader and Store foundation

The storefront (`apps/storefront`, port 3000) is Wolly’s consumer Web Reader surface. The first step establishes navigation, account entry and protected reading/store areas. The user explicitly selected the foundation before catalog and purchasing implementation.

## Routes and account flow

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
