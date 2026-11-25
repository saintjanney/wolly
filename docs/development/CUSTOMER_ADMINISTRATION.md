# Back-office customer administration

Implemented 25 November 2026. Any enabled, verified platform staff member can open **Users** at `/users` in Back Office. Invitation permission remains a separate capability; staff do not need `canInvite` to view/manage customers.

## Directory and profile

The directory queries customer `accounts.users` and their personal accounts only. Staff identities and pending invitations/registrations are excluded. A matching email does not exclude an independently created customer account: the reader/creator principal still appears, while its staff principal does not.

Search by name/email is case-insensitive and literal. Results use stable user-ID cursor pagination (25 per page by default, maximum 100); Load more retrieves subsequent pages. Disabled accounts remain visible. List summaries omit DOB/phone; View profile loads the customer name, email, date of birth, optional phone/country, email verification, default reader profile, joined date and IDs. Joined date is when signup verification created the customer record, not the time a pending form was first submitted.

## Account and creator controls

- **Disable account** sets the personal account's `enabled` flag false, revokes all customer sessions and consumes pending customer OTP challenges in one transaction. Existing web/mobile sessions are denied by the API, and no new customer sign-in email is delivered while disabled. Unknown/disabled sign-in responses remain generic.
- **Enable account** restores eligibility for a fresh OTP sign-in. It does not revive old sessions or codes.
- **Activate/deactivate creator mode** changes the existing account-level `creator_enabled` flag. It does not create a second identity, rewrite the reader profile or publish content. Existing authenticated customer-session reads return the current flag. Future creator commands must enforce current account state/capability on every request; publishing/finance tools are not implemented by this flag.
- A disabled account cannot access Wolly regardless of its creator-mode setting. The creator setting is preserved independently and can be managed while disabled. Staff accounts sharing the email remain unaffected.

Every change has a confirmation and optional reason. The caller sends the profile's current management version. A stale version returns `409 user_state_conflict`; the UI offers Reload profile before a new confirmation. Actual changes record actor, action, customer/account IDs, before/after flags, timestamp and optional reason in the staff audit table. Explicit set operations and no-op updates avoid accidentally toggling state on retries.

All mutation authorization is rechecked and locked inside the transaction. Customer issuance/verification and staff disable use the same email lock order; account row locks prevent a concurrent OTP verification from creating a valid session after disable. Staff-session revocation/disable continues to block administrative requests. Customer IDs cannot be used to edit staff permissions, staff status or staff profile details.

## Contract and persistence

`003_customer_administration.sql` adds enabled/management-version columns to personal accounts and JSON audit details. Existing accounts default to enabled; original migrations are unchanged. Apply migrations before starting the updated API. There are no database calls in web apps.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/api/v1/staff/users?q=&cursor=&limit=25` | Paginated customer summaries |
| GET | `/api/v1/staff/users/{userId}` | Customer/default-profile details |
| POST | `/api/v1/staff/users/{userId}/status` | Set `enabled`, with `expectedVersion` and optional `reason` |
| POST | `/api/v1/staff/users/{userId}/creator-mode` | Set creator-mode `enabled`, with `expectedVersion` and optional `reason` |

The executable OpenAPI contract generates the typed web DTOs; the shared staff transport validates summary/detail and pagination payloads. The back-office proxy permits only these customer route shapes and forwards only the staff cookie, with same-origin mutation checks and bounded bodies. Staff management is web-only; the reader's account wire shape is unchanged.

## Verification

Go/PostgreSQL tests cover directory exclusion, matching customer/staff emails, search/pagination, details, account/creator changes, all-device session revocation, pending OTP invalidation, disabled login, re-enable without restored sessions, fresh sign-in, staff/customer separation, actor permissions, stale versions, audit records, CSRF and concurrent verification/disable. Shared-client tests cover query encoding, required pagination, versions, explicit states and conflicts.

`scripts/smoke-staff.py` uses fresh disposable PostgreSQL/private email delivery for the real browser journey. It includes Users search/profile, creator activation/deactivation, disable/re-enable, fresh customer sign-in, independent same-email staff access, non-inviter staff management and stale-profile recovery. Existing staff sign-in/invite/logout checks still run. No real customer account is modified by the test suite.
