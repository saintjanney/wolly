# Wolly Back Office

Independent Next.js module, port 3002. Run `npm run dev --workspace @wolly/backoffice` with the configured Go API. Platform staff authentication is invitation-only and separate from reader/creator authentication, even when email addresses match.

`/accept-invitation` accepts private emailed setup links and required name/phone details, then redirects to `/sign-in`. Sign-in uses a six-digit OTP with fifteen-minute expiry, retry/resend and server-side session revocation on sign-out. `/` is protected by the staff session and displays invitation management only for staff with invitation permission. The server enforces that permission on every invitation command.

See [back-office account setup](../../docs/development/BACKOFFICE_ACCOUNTS.md) for migrations, first-administrator bootstrap, trusted email-link origin, SMTP/local email and test commands. There is no public staff signup or bootstrap route. `WOLLY_API_ORIGIN` is server-only. The same-origin proxy accepts staff routes and forwards only the staff cookie.

UI lives under `src/features/staff`; shared typed wire transport lives in `packages/api-client`. No cross-app UI import, browser bearer token or database access is used. Catalog review, publishing, finance, support, full role administration and MFA remain later rebuild work. Legacy screens remain excluded reference under `legacy/apps/backoffice`.

The **Users** directory at `/users` now supports paginated customer search, profile details, account enable/disable and creator-mode activation/deactivation. Every active staff member may manage customer accounts; staff identities remain separate. Changes require confirmation/current versions and are audited. See [customer administration](../../docs/development/CUSTOMER_ADMINISTRATION.md).
