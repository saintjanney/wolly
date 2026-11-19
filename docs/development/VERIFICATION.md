# Restructure verification — 14 November 2026

Verified locally against the new workspace, not a deployed environment:

- Go race tests and vet: pass, including the commercial truth table and implemented OpenAPI operation/status/envelope checks.
- Contract drift and module boundary checks: pass.
- All six active npm workspace typechecks: pass.
- Four Next.js application production builds and converter TypeScript build: pass.
- Shared transport validation/error tests: 2 pass.
- Four built web apps exercised against a temporary Go server: page/proxy/capabilities, business readiness 503 and unknown-route 404 all pass. Temporary processes stopped afterward.
- Active Flutter reader: analyzer clean; capability parsing/version/type test passes. Native application IDs were restored to their original values; no APK/iOS build or physical-device reading/playback/distribution is claimed.
- Converter regression fixtures: 61 tests pass with a real local Chromium. EPUBCheck and Poppler suites skip locally because those tools are absent; the separate CI converter job installs and runs them. Full rendition validation is not claimed from the partial local environment.
- Clean dependency installation reports zero npm vulnerabilities at this snapshot. Root overrides select patched PostCSS/minimatch versions; converter lint passes with the resolved graph. Re-audit when dependencies change.
- Active package lock contains no Firebase/Firestore SDK packages. File-link and whitespace checks pass. Legacy migration reference is deliberately outside the active dependency graph.

Not exercised locally: Docker/PostgreSQL (Docker CLI unavailable), production signing/hosting, authentication, storage, queues, business endpoints, provider payments or end-to-end legacy feature migration. Those capabilities are not implemented/advertised as ready. CI definitions were authored but no remote Actions run was triggered by this task.

## Account creation — 19 November 2026

- Applied/reapplied the checksummed accounts migration against a new isolated local PostgreSQL instance. Real database race tests pass for profile validation, optional phone, pending versus verified identity, six-digit delivery, expiry, failed-attempt limits, resend invalidation, concurrent verification, persistence and session revocation. HTTP integration verifies cookie flags, origin rejection, anonymous denial and unexpected privilege fields.
- Built storefront proxy smoke passes registration → private development email → verification → session retrieval → logout/denial; OTP replay is rejected. Temporary app servers were stopped. No real SMTP provider credentials were supplied, so actual external delivery is not claimed.
- All web production builds and workspace typechecks pass; generated-contract drift, module boundaries and Go vet pass. Flutter analyzer is clean and both wire-contract tests pass. No native-device interaction is claimed.
- Core API business readiness remains unavailable; account registration is a separately enabled capability when configured. Mobile sessions are memory-only in this slice. Full B2, creator activation, membership/profile roles and public rollout remain separate acceptance work.


## Email OTP sign-in — 19 November 2026

- PostgreSQL-backed Go race tests and vet passed, including preserved reader identity, cross-email code rejection, unknown accounts, wrong codes, expiry, replacement codes, replay and attempt limits.
- Full built-storefront proxy smoke passed with private development email delivery: sign-in, wrong-code retry, server expiry, resend, earlier-code denial, cookie session and logout.
- Browser recovery fixtures passed on storefront and Creator Hub: direct `/sign-in`, wrong-code retry, server/local expiry notices, disabled expired verification, resend, welcome, reload restoration and logout.
- Web typecheck and production builds passed; OpenAPI drift and module boundaries passed. Flutter analysis and all three tests passed, including native recovery codes and bearer-session transport.
- SMTP provider delivery and physical native-device acceptance have not been tested. Native session storage remains memory-only.


## Account surface integration — 19 November 2026

Storefront and Creator Hub now use the shared typed cookie account client; the native reader opens account creation/sign-in directly and shares an app-owned bearer session. Five API-client tests passed, plus web typecheck and production builds, browser form tests on both web apps, and real Go/PostgreSQL/email-outbox flows through both proxies. Flutter analysis and all five tests passed, including form registration with phone/country, OTP retry, failed/successful sign-out, sign-in and shared account state. The actual native HTTP adapter also passed against Go/PostgreSQL for creation, email verification, sessions, logout revocation, sign-in and resend. Contract drift, module boundaries and whitespace checks passed.

The local Creator Hub upstream was replaced with the current configured account API; the separate private development database/email configuration lives under ignored `.local/`. No external email, deployment or production database was used.


## Web Reader and Store foundation — 19 November 2026

Storefront typecheck and production build passed. Browser checks passed for registration/sign-in redirects to `/reader`, restored sessions, My Library/Store navigation, mobile overflow, failed/successful logout, browser Back after logout, expired-session redirects, service-outage retry and allowlisted return destinations. Desktop Library and mobile Store screenshots were inspected. The Go/PostgreSQL/email smoke also loaded the new reader and Store pages using the verified real cookie session. Contract drift, module boundaries, shared account client tests and whitespace checks passed. This is the explicitly requested UI foundation; catalog, content rendering and checkout remain unavailable.


## Web Reader development runtime repair — 19 November 2026

Separated Next.js development output (`.next-dev`) from production output (`.next`) in all web modules, so production builds cannot overwrite active development chunks. Updated ignored/generated paths and boundary scanning. Browser smoke now supports `WOLLY_SMOKE_MODE=development`, checks uncaught browser runtime/hydration errors, and closes development process groups. The development run exposed locale-dependent country labels differing between server and Chromium; both web account forms now render stable ISO codes initially and load localized labels after hydration.

Storefront development-mode browser checks passed for authentication, OTP recovery, Library/Store navigation, session restoration/revocation, outage recovery and safe return destinations with no uncaught runtime/hydration errors. Web typechecks and all production builds passed. The development storefront was restarted on port 3000 using the isolated output. Existing browser tabs with old bundles should reload once.
