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


## Invitation-only Back Office — 25 November 2026

Implemented independent staff identities, invitation acceptance with required names and phone parts, fifteen-minute email OTPs with retry/resend, staff cookie sessions, invitation permissions and sign-out. The same email may identify separate customer and staff accounts; sessions and profiles are never promoted or shared. The user's clarification means the invitation is the setup/verification link, with no second welcome-verification step after OTP login.

PostgreSQL-backed Go race/HTTP tests and vet passed, including concurrent invitations/acceptance, matching reader emails, staff/customer credential isolation, required details, duplicate invitations, OTP expiry/attempt limits, permission checks, disabled staff and logout revocation. All seven shared web-client tests passed, along with web typechecks/builds, OpenAPI drift, module boundaries and whitespace checks. Real browser tests passed through Go/PostgreSQL/private email delivery for account setup, OTP retry/expiry/resend, protected sessions, same-email reader/staff separation, invitation permissions/duplicates and sign-out in production and development. Browser runtime/hydration and mobile overflow checks passed; desktop/mobile staff screens were inspected. The forms remain disabled until hydration and use POST to avoid early native GET submissions containing contact details.

The additive local staff migration was applied, the development API refreshed and Back Office made available on port 3002. No real administrator was invited by the implementation tests; bootstrap instructions are in BACKOFFICE_ACCOUNTS.md. SMTP provider delivery remains unconfigured/unverified; all test emails were private local files in isolated disposable test databases/outboxes.


## Timestamped and organised email outbox — 25 November 2026

Reader/creator and staff OTP emails now retain UTC creation/expiry times in their queued bodies and receive a mail Date header plus UTC Sent time when dispatched. Local delivery routes customer mail to `reader-creator/`, staff invitations to `staff/invitations/` and staff OTPs to `staff/otps/`. Directory tests verify all categories, timestamps, Date parsing and private file/directory permissions. PostgreSQL-backed Go race tests and vet passed, as did real reader/native and staff browser flows through the new folders. Contract drift, module boundaries and whitespace checks passed.

The five existing development emails were preserved and moved; all five had authoritative database creation/expiry records. Their old file modification times were preserved for sorting and explicitly labeled as legacy local-file send-time estimates. No codes or setup-link tokens were changed, and validity was not extended. The local API was rebuilt/restarted to write future emails into the new structure. SMTP receipt was not tested; Sent time denotes dispatch/submission, not inbox receipt.


## Back-office customer administration — 25 November 2026

Added the protected Users directory, literal name/email search and cursor pagination, customer/default-profile details, and confirmed account/creator-mode controls. Staff principals are excluded, while a separate customer using a staff email remains visible. All enabled staff can manage customers independently of staff-invitation permission. Changes use expected versions and write structured before/after audit records. Disable revokes customer sessions and pending OTPs transactionally; re-enable requires new sign-in and does not restore old credentials.

Go/PostgreSQL race/HTTP tests and vet passed for pagination, profile data, identity exclusion/separation, actor permissions, account/creator transitions, disabled sign-in, session/OTP revocation, stale versions, audits, CSRF and verification/disable races. Eight shared-client tests, web typechecks/builds, contract drift, boundaries and whitespace checks passed. Real Go/PostgreSQL/browser flows passed in production and development for profile/search, creator activation/deactivation, account disable/re-enable, fresh sign-in, independent staff access and stale-profile reload. Desktop/mobile screenshots were inspected; the mobile table scrolls horizontally and names provide direct profile access.

The additive local customer-administration migration was applied and the API refreshed without changing existing account states or sessions. Back Office `/users` is available on port 3002; no real customer was enabled/disabled or had creator mode changed by implementation tests. Existing staff authentication/invitation tests continue to pass.


## Grammarly body-attribute hydration warning — 25 November 2026

Reproduced the reported warning by injecting `data-new-gr-c-s-check-loaded` and `data-gr-ext-installed` before back-office hydration. The clean page had no warning; those exact attributes caused it before the fix. The root body now uses React's one-element `suppressHydrationWarning` escape hatch for extension-owned shell attributes; nested app rendering still has normal hydration diagnostics. See [Next.js guidance](https://nextjs.org/docs/messages/react-hydration-error).

`node scripts/check-backoffice-hydration.cjs` passed on the running development app: clean hydration, simulated Grammarly body attributes without warnings, working controlled email input, and a deliberately injected nested-input mismatch still detected. No OTP was requested or account data changed. Back-office typecheck/build, contract drift, boundaries and whitespace checks passed. The full staff smoke now also captures hydration console errors, not only uncaught page errors. Existing browser tabs should reload once to clear the old overlay.
