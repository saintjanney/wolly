# Wolly Web Reader

Independent Next.js application, port 3000. From the root: `npm run dev --workspace @wolly/storefront`. Start the Go API first with `make api`. `.env.example` documents its server-side API origin; do not expose secrets through browser configuration.

`src/app/` owns routes/UI; add functionality under `src/features/<feature>/` with view/application/API adapters. Share only the versioned transport client, never another app's components or backend storage models. The public home introduces Web Reader. `/reader` provides the authenticated library foundation and `/reader/store` provides the Store foundation. `/register` and `/sign-in` are connected to the Go account APIs through the same-origin proxy and shared `createAccountClient`. Verified accounts get cookie sessions and redirect to Web Reader, which includes a Sign out action; OTP retry, expiry and resend are integrated. Unsupported requests fail explicitly.

Original screens are preserved at `../../legacy/apps/storefront` for deliberate per-feature porting. Account mutations validate same-origin requests and use HttpOnly session cookies. PostgreSQL migrations and email configuration are required; see [account setup](../../docs/development/ACCOUNT_CREATION.md). Scoped profiles, creator activation, staff permissions and other business endpoints remain roadmap work. This scaffold has no browser tokens, cloud SDK or direct database access.

See [Web Reader foundation](../../docs/development/WEB_READER.md) for route ownership, session protection and remaining catalog, reading and purchase work.
