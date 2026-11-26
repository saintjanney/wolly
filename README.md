# Wolly

All ongoing development and CI builds use `main`. The Go rebuild has been integrated into this branch; older planning references to `Go-Rebuild` describe its history.

Account creation is now implemented as a PostgreSQL-backed email-OTP slice. See [setup, flow and limits](docs/development/ACCOUNT_CREATION.md). It creates reader identity with creator access off; it does not complete all authentication/product milestones.

A modular monorepo for the Go rebuild: independent web/Flutter frontend apps, a modular Go API/worker, explicit wire contracts, and isolated supporting adapters.

```
apps/                 storefront, creator-hub, backoffice, blog, reader
backend/go/           cmd/api, cmd/worker, internal domain modules, migrations
contracts/openapi/    implemented HTTP wire contract
packages/api-client/  shared web transport and generated DTOs
services/converter/   isolated manuscript conversion implementation
infra/local/          optional PostgreSQL development container
legacy/               excluded pre-rebuild UI/server/schema references
docs/development/     concrete workspace and module rules
docs/rebuild/         product scope, architecture, roadmap and release plan
```

For the exact first implementation slice, read [Start rebuilding Wolly](docs/development/START_HERE.md).

Start the API with `make api`. In another terminal:

```
npm ci --ignore-scripts
npm run dev --workspace @wolly/creator-hub
```

Web apps use ports 3000–3003 (storefront, Creator Hub, Backoffice, blog). Each has its own README and server-only `.env.example`. Mobile uses its own Flutter package; see [reader setup](apps/reader/README.md).

Account/staff authentication and customer administration are implemented. The [first web publishing milestone](docs/development/FIRST_PUBLISHING.md) now connects Creator Hub drafts and uploads, staff approval, free-book discovery and PDF reading with saved progress. It requires migrated PostgreSQL, an enabled publishing API and the separate conversion worker. Payments, organisations, households and native content reading remain planned. Aggregate product readiness stays unavailable; no production rollout is implied.

Use `make test`, `make check`, `make build` and the [workspace guide](docs/development/WORKSPACE.md) for commands, boundaries, contract generation, CI and later service extraction. No active Firebase runtime or automatic deployment remains. Nothing has been deployed and no external cloud resources have been changed.

Product decisions and release sequencing start in [the rebuild index](docs/rebuild/README.md). The current executable API/schema boundary is described in [SCHEMA.md](SCHEMA.md).

Back-office staff invitations, setup and separate OTP sessions are implemented. See [first administrator and back-office setup](docs/development/BACKOFFICE_ACCOUNTS.md).
