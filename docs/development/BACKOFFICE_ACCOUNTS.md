# Back-office invitations and authentication

Implemented 25 November 2026. Platform staff authentication is invitation-only and independent from reader/creator authentication. The same normalized email may identify a reader and a staff member, but they have separate IDs, profile details, OTP challenges, session tables, cookie names and digest namespaces. Neither session can enter the other system. This reuses the PostgreSQL connection and email transport without granting customer accounts staff permissions.

## Journey

1. A signed-in staff member with invitation permission enters an email. An existing **staff account or unexpired pending staff invitation** returns `409 staff_email_exists`; a reader/creator email is allowed.
2. The API queues an encrypted invitation email containing a one-use account-setup link. Links expire after 48 hours. The token is hashed in the database; the raw token exists only in the encrypted outbox and recipient email. It is never returned by the invitation API.
3. `/accept-invitation#token=...` reads and removes the fragment from browser history. The token is submitted in a bounded JSON request; it does not appear in server query strings or referrers. Inspection does not consume it.
4. The invitee supplies first name, last name, a country calling code (for example `+233`) and national phone number. Both phone fields are required, with at most 15 digits combined. Numbers are contact details, not verified phone ownership. Email cannot be changed through setup; it comes from the invitation.
5. Setup atomically creates the independent staff identity and consumes the invitation. It issues **no session** and redirects to `/sign-in?setup=complete`.
6. Staff sign-in sends a cryptographically random six-digit OTP valid for **15 minutes**. Resend waits 60 seconds, rotates the challenge and invalidates earlier codes. Five wrong six-digit attempts exhaust a challenge; issuance is limited to five/hour/email and thirty/hour/direct peer IP. Unknown, reader-only and disabled addresses receive generic challenge responses without email delivery.
7. Correct OTP verification creates an eight-hour HttpOnly, SameSite=Strict `wolly_staff_session` cookie. Secure cookies are required outside explicit local outbox mode. `/` verifies that cookie against an enabled staff record before rendering the back office.
8. Sign-out revokes the current staff session and clears only its cookie. A matching reader/creator session remains valid. Staff without `canInvite` can access their staff home but cannot create invitations. Server authorization enforces this independently of UI visibility.

The user's clarification replaces the unfinished welcome-verification step: **the emailed invitation is the setup/verification link; there is no second verification link after OTP login**. Setup proves possession of the invitation; OTP login is still mandatory before staff access. There is no public staff signup or HTTP bootstrap endpoint.

## First administrator and local setup

Apply all additive account migrations before starting the updated API. `001_accounts.sql` is unchanged; `002_staff_accounts.sql` adds staff-owned tables. Migration versions/checksums are recorded and checked on repeat runs.

Load the existing API environment, then run from the repository root:

```sh
set -a
source .local/accounts.env
set +a
go run ./backend/go/cmd/migrate
# Supply the actual first administrator's email here:
go run ./backend/go/cmd/staff-invite -email your-email@example.com
```

The command only queues the first invitation; a configured API process must be running to deliver the durable outbox. The first administrator can invite additional staff. Bootstrap refuses once any staff account or active first invitation exists, serializing concurrent attempts. It does not silently promote an existing reader or output raw setup tokens. No real first-administrator email has been selected or invited by implementation tests.

Set `WOLLY_BACKOFFICE_ORIGIN` to the trusted HTTPS origin used in setup links. Explicit local email-outbox mode defaults it to `http://localhost:3002`. User-supplied Host/Origin headers never determine invitation destinations. Production email delivery uses the existing SMTP settings; local staff invitations are in ignored `.local/email/staff/invitations/` and staff OTPs in `.local/email/staff/otps/`. OTP emails include UTC creation, expiry and dispatch timestamps plus a mail Date header. Reader/creator mail is separate in `.local/email/reader-creator/`. Origin, database and secret settings are server-only.

Run `npm run dev --workspace @wolly/backoffice` and open `http://localhost:3002`. Use the emailed link to set up the first invited account, then sign in. The back-office proxy only allows staff auth/invitation mutations and safe diagnostics; it forwards only the staff cookie and does not expose customer signup/sign-in routes.

## Contract and ownership

Implemented HTTP routes are in OpenAPI and the shared typed `createStaffClient`:

| Method | Route | Access |
| --- | --- | --- |
| POST | `/api/v1/staff/invitations` | Enabled staff session with `canInvite` |
| POST | `/api/v1/staff/invitations/inspect` | Valid setup token |
| POST | `/api/v1/staff/invitations/accept` | Valid setup token plus required details |
| POST | `/api/v1/staff/auth/email-challenges` | Generic email challenge response |
| POST | `/api/v1/staff/auth/email-resends` | Original staff challenge ID |
| POST | `/api/v1/staff/auth/email-verifications` | Correct unexpired staff OTP |
| GET | `/api/v1/staff/auth/session` | Enabled staff cookie session |
| POST | `/api/v1/staff/auth/logout` | Current staff cookie, idempotent |

`accounts` owns staff identities, invitations, OTPs, sessions, encrypted outbox and audit events for invitation/acceptance/OTP confirmation. `internal/app` mounts routes only when account persistence and staff link origin are configured; `staff_accounts` is a separate capability. Broader operational tools and the complete staff permissions/MFA/device-management roadmap remain unimplemented. This is not blanket publishing, financial or support authority.

## Verification

Use `WOLLY_TEST_DATABASE_URL` only with disposable PostgreSQL. Go race/HTTP tests cover duplicate and concurrent invitations, one-use acceptance, existing reader emails, scoped permissions, fifteen-minute expiry, wrong codes, resend, replay, disabled users, separate cookies/tokens, CSRF and logout revocation. The generic account tests also run to catch reader/creator regressions. Contract generation and shared web-client tests cover the new wire types and stable errors.

After building back office, run `scripts/smoke-staff.py` with a **fresh, empty disposable database**. It runs the bootstrap command, temporary Go/Next servers, PostgreSQL and private development email delivery, then exercises the real browser journey—including a reader email invited to an independent staff account. Add `WOLLY_SMOKE_MODE=development` for development bundles. No authentication response is mocked, no external email is sent, and no production/developer account data is reset by this smoke script. It leaves test database lifecycle to the caller and stops temporary servers. Browser tests check runtime/hydration errors and mobile overflow.

## Customer administration

Any enabled staff account can now use the Users directory, view customer profiles, set account status and change creator mode. `canInvite` still controls staff invitations only. See [customer administration](CUSTOMER_ADMINISTRATION.md) for contracts, transactional revocation, audit/version rules and tests.

To check extension compatibility without changing accounts, run `node scripts/check-backoffice-hydration.cjs` against the running Back Office. It reproduces Grammarly's body attributes and verifies that normal nested hydration checks remain active.
