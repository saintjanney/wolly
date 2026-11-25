# Account creation and email OTP — 19 November 2026

Implemented on the Go rebuild: registration collects first name, last name, date of birth and email; optionally an international phone number and its ISO country. A pending challenge is not a verified user. Correct verification creates a personal account and default reader profile in the same PostgreSQL transaction and issues an eight-hour session. Creator capability defaults to false; this flow cannot activate creators or staff. Phone numbers are declared, not verified, and their country is stored separately from residence.

## Run locally

Provision PostgreSQL (the existing `make infra-up` Compose path or an equivalent local instance). Export `WOLLY_DATABASE_URL` and a stable random `WOLLY_AUTH_SECRET` of at least 32 bytes. See `backend/go/.env.example`; files are documentation and are not automatically sourced. Use `make migrate` before `make api`. Migrations are explicit, checksum-tracked, idempotent and serialized by a transaction advisory lock.

For local testing, explicitly export `WOLLY_DEV_EMAIL_OUTBOX=../../.local/email` before `make api`. This enables private mode-0600 `.eml` files under the ignored root `.local/email`, written by the durable email dispatcher in the API process. Reader/creator messages are in `.local/email/reader-creator/`; open the email matching the returned challenge ID to find the code. Staff invitations and codes are separated into `.local/email/staff/invitations/` and `.local/email/staff/otps/`. No code is returned by the API or logged. Development outbox mode also permits non-Secure cookies for local HTTP and must not be enabled for production. The API working directory matters for relative paths.

For actual delivery, unset `WOLLY_DEV_EMAIL_OUTBOX` and supply `WOLLY_SMTP_ADDRESS`, `WOLLY_EMAIL_FROM`, and provider credentials `WOLLY_SMTP_USERNAME`/`WOLLY_SMTP_PASSWORD` as required. Port 465 uses implicit TLS; other ports require STARTTLS. Certificate checks are enabled. SMTP credentials have not been supplied or tested against a real provider by this task. Configure HTTPS for actual web/mobile use; SMTP mode emits Secure web cookies.

Start a web app with `npm run dev --workspace @wolly/storefront` (port 3000) or `@wolly/creator-hub` (3001), then open `/register` for creation or `/sign-in` for existing-account email-code sign-in. Each app owns its account UI under `src/features/accounts` and uses the shared typed browser account transport in `packages/api-client` (HttpOnly cookie, same-origin requests, bounded timeout and recovery error codes). The native reader opens account creation/sign-in directly, without requiring a successful capability diagnostic first; configure its reachable API origin as in its README.

## Flow and implemented endpoints

- `POST /api/v1/auth/registrations`: validate profile fields and queue an encrypted verification email; returns 202 with opaque `challengeId`/expiry, not the OTP. No verified account exists yet.
- `POST /api/v1/auth/email-verifications`: `challengeId`, six-digit `code`, `client: web | mobile`. Consumes the challenge once; creates account/profile for registration or accesses the existing user for login. Web returns an HttpOnly SameSite=Strict cookie and no bearer token; native requests return a bearer token, rejecting browser-origin requests that ask for mobile tokens.
- `POST /api/v1/auth/email-challenges`: existing-account passwordless sign-in, using a fresh emailed code. Registration and sign-in have generic challenge responses; ineligible requests never authenticate or send codes.
- `POST /api/v1/auth/email-resends`: rotates a challenge after cooldown and invalidates prior codes.
- `GET /api/v1/auth/session`: own verified account only, using cookie or bearer session. Includes personal/default-profile identity and creator=false.
- `POST /api/v1/auth/logout`: revokes server-side session and clears web cookie.

OpenAPI, generated web types and verified native parsing describe the new wire contract. Browser mutation proxies validate Origin, forward only allowlisted routes and cookies, bound request bodies, and never expose server mail secrets. Account APIs reject unexpected fields (including client-supplied creator permissions) and use finite request/database/provider timeouts. Unknown business features remain disabled; aggregate business readiness remains 503. The separate `account_registration` capability is enabled only when configured successfully.

## Verification and abuse controls

Six digits are generated using cryptographic randomness. Codes expire after ten minutes, allow five failed six-digit attempts, and cannot be replayed. Resend waits sixty seconds; email requests are limited to five/hour and source IP to thirty/hour using persisted counters/transaction locks. Email normalization and unique DB constraints prevent duplicate verified identities; concurrent verification issues exactly one account/session. OTPs and bearer tokens are stored only as keyed digests. Outbox payloads are encrypted separately from their digest, delivery is leased/retried, and delivered payloads are cleared. Ambiguous SMTP success can send the same email again, but cannot create multiple accounts or grants.

Email delivery runs in the API process for this slice with a durable database lease, not the currently idle generic worker. Run at least one configured API process to drain the outbox. Production deployments with reverse proxies must deliberately define trusted client-IP forwarding/rate policy; the current service uses the direct peer IP rather than trusting spoofable forwarded headers. Records/expired-session cleanup and a defined pending-registration PII retention job remain an operational follow-up before public rollout. Startup does not apply migrations or silently fall back to memory.

## Scope and remaining work

This replaces the initial email/password assumption for the requested account creation/sign-in slice. Email verification is not proof of real-world age, phone ownership or authority to publish. The request collects date of birth; independent minor-account eligibility/guardian consent is not inferred or implemented by checking a date. Creator activation, organisation enrollment, restricted household principals, MFA, phone verification, identity linking and content endpoints remain separate work.

Native sessions are memory-only for now. Restarting the reader requires a new email sign-in; tokens are never written to insecure preferences. Secure persistent storage, rotating mobile refresh credentials and session/device management are required before claiming the full B2 mobile lifecycle. Web sessions survive ordinary reload via the HttpOnly cookie and database-backed session. Account creation enables the reader identity, not yet the roadmap's reading-content features.

## Test against real PostgreSQL

Set `WOLLY_TEST_DATABASE_URL` to a dedicated disposable database, then run `go test -race ./internal/accounts/...` from `backend/go`. The suite applies/reapplies migrations and checks validation, optional phone, no preverification user, delivery, replay, expiry, retry limit, resend invalidation, concurrent consumption, persisted session lookup, logout, browser cookies/origin checks and rejected privilege fields. Tests skip explicitly without this variable. Never use a production database.

Web typecheck/build, contract generation/boundary checks and Flutter analyze/tests are required with this change. The native parser test verifies account/default-profile identity and creator=false. Real SMTP delivery and native device behavior need deployment/provider acceptance in addition to these local tests.

## Sign-in recovery — 19 November 2026

Sign-in accepts a normalized valid email address and sends a fresh six-digit code only for an existing verified account. Unknown addresses receive the same challenge response without email delivery or account creation. The verification page displays the requested email, remaining code lifetime and resend cooldown. A wrong code returns `422 invalid_otp` and allows another attempt. Expired codes return `422 otp_expired`; the fifth incorrect attempt returns `422 otp_attempts_exceeded`. Both require a new code. Clients show an expiry notice and disable verification when their local ten-minute deadline passes; server verification remains authoritative.

Resend accepts only the opaque challenge ID, retains its original email and registration/sign-in purpose, and replaces earlier codes. Web and native clients clear the input and restart expiry/cooldown for the replacement challenge. Successful sign-in reuses the same user, personal account and reader profile; it cannot create a new identity or grant creator access. Web restores its session on page reload; native tokens remain memory-only as described above.

The PostgreSQL suite covers email normalization, unknown/invalid emails, cross-account code rejection, retries, expiration, resend, exhausted attempts, replay and preserved account identity. `scripts/smoke-registration.py` also exercises sign-in recovery through the built storefront proxy and development email delivery. After web builds, `node scripts/smoke-sign-in-ui.cjs` runs controlled browser fixtures against both web apps for wrong-code recovery, server/local expiry, resend, successful login, reload and logout. Flutter tests check recovery error codes and bearer-token use with a local HTTP fixture. Provider SMTP and physical-device acceptance remain outside these local checks.

## Integrated surface verification

Storefront and Creator Hub provide `/register` and `/sign-in`; each verifies the current cookie session. Storefront redirects verified accounts to `/reader` (Web Reader), where sign-out is available; Creator Hub retains its account welcome view. Customer authentication does not grant Creator Hub publishing permissions or backoffice staff access. Mobile account screens receive the app-owned `AccountApi` and use explicit registration, sign-in, resend, verification, session and logout methods. Native session/account state is retained for the current app instance and cleared after successful server-side logout. A failed logout keeps the account visible with a retryable error.

Run `WOLLY_SMOKE_WEB_APP=creator-hub` with `scripts/smoke-registration.py` to exercise the Creator Hub proxy, or omit it for storefront. With the Dart SDK available, add `WOLLY_SMOKE_NATIVE=1` to run the real native adapter against the same temporary Go API and private email outbox. This requires the explicitly disposable `WOLLY_TEST_DATABASE_URL`; test scripts adjust challenge clocks to avoid minute-long cooldown waits. The native test checks registration, bearer sessions, sign-out denial, sign-in, wrong-code retry, resend and preservation of reader identity. Browser and Flutter UI fixtures separately verify form wiring and failure states. No production database or real email recipient is used by these smoke tests.

### Current local workspace

The local development account API has been configured on `127.0.0.1:8080`, backed by an isolated project PostgreSQL database on port 55440. Private configuration, database files and generated credentials are under ignored `.local/`; none are committed. Development emails appear in `.local/email/reader-creator/<challengeId>.eml`, rather than external inboxes. Creator Hub uses its default upstream and runs at `http://localhost:3001`.

To restart this local setup, start PostgreSQL with `pg_ctl -D .local/postgres -l .local/postgres.log -o '-h 127.0.0.1 -p 55440' start`, then load `.local/accounts.env` into the shell environment before starting the API from the repository root:

```sh
set -a
source .local/accounts.env
set +a
go run ./backend/go/cmd/api
```

Use separate terminals for the API and `npm run dev --workspace @wolly/creator-hub`. Development output uses `.next-dev`; production output uses `.next` so builds do not overwrite active development bundles. These local HTTP/email settings are development-only; actual email delivery requires the SMTP/HTTPS setup above.


## Email timestamps and local folders

OTP emails now contain **Created at**, **Expires at** and **Sent at** timestamps in UTC. Creation/expiry are recorded when the code is issued and retained in the encrypted queue. Sending adds an email `Date` header and the dispatch timestamp; delivery retries can therefore have a later Sent time without changing the original creation or expiry. The Sent time denotes local file delivery or SMTP submission, not proof that a remote inbox received the message. Reader and Creator Hub use the same customer-email folder.

```text
.local/email/
  reader-creator/
  staff/
    invitations/
    otps/
```

Each `.eml` retains its message ID filename, so references remain deterministic and file modification times can be used for sorting. Local folders/files remain private (0700/0600) and ignored by Git. Existing flat emails were preserved and moved into these folders. Legacy files use database creation/expiry times when available; a legacy send timestamp inferred from the original file modification time is explicitly labeled as such. Moving old messages does not extend a code or invitation’s validity.
