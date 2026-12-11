# Wolly contracts and schema ownership

The implemented HTTP contract is [OpenAPI v1](contracts/openapi/wolly.v1.json). It defines diagnostics plus registration, email OTP verification/resend/sign-in, current-account sessions and logout. The accounts module owns its explicit PostgreSQL migration and checksum ledger; full application readiness remains disabled. Web DTOs derive from it in `packages/api-client`; native reader parsing is verified with explicit wire fixtures. Add generated/verified Dart business DTOs when business contracts are introduced.

Proposed domain schemas are documented in [entity relationships](docs/rebuild/ENTITY_RELATIONSHIPS.md), [accounts](docs/rebuild/ACCOUNTS_AND_USER_GROUPS.md), [profiles](docs/rebuild/READER_PROFILES_AND_HOUSEHOLDS.md) and [commercial policy](docs/rebuild/CONTENT_OFFERS_AND_SUBSCRIPTIONS.md). Proposed entities are not yet persisted SQL tables or public endpoints. Module-owned SQL migrations and a runner are required before database readiness is enabled.

The historical Firestore shape documentation is preserved at [legacy/SCHEMA.md](legacy/SCHEMA.md), with original TypeScript/Dart models under `legacy/packages/schema` and `legacy/apps/reader`. It is migration evidence, not an active package or new API schema. No existing Firestore document was changed or deployed by this branch restructure.

Every wire change updates OpenAPI, generated/verified clients, Go handlers and contract tests together. Every SQL change owns a versioned migration and authorization/concurrency evidence. No frontend imports storage models or accesses the database directly. See [workspace boundaries](docs/development/WORKSPACE.md).

Platform staff authentication has its own additive schema in `backend/go/internal/accounts/migrations/002_staff_accounts.sql`: staff users, invitations, challenges, sessions, encrypted email outbox and audit events. Staff and reader identities remain independent even for matching emails.

`003_customer_administration.sql` adds personal-account enablement and management versions plus structured staff-audit details. Disabling a customer account revokes customer sessions/challenges without changing an independent staff account sharing its email.


## First publishing schema (2026-11-25)

Domain migrations now persist public creator profiles, catalogue series/drafts with distinct edition/language/delivery IDs, immutable media originals/derivatives and fenced jobs, scoped creator rights assertions, frozen submissions/terms, staff decisions/publication revisions/audits, reader libraries and per-revision page progress. They live under each owning module’s `migrations/001_*.sql` and use a checksummed product migration ledger. The accounts schema remains independently owned.

The concrete first slice and limits are documented in [FIRST_PUBLISHING.md](docs/development/FIRST_PUBLISHING.md). OpenAPI now includes creator, staff publishing and reader library/content/progress endpoints. TypeScript DTOs, product response validation schemas and Dart DTOs are generated together by `npm run contracts:generate`. Broad entities in the rebuild plans are still target scope; this does not claim full R1 or all editorial/translation variants are implemented.

The reading domain adds `002_epub_progress.sql`: format, EPUB CFI and bounded progression, preserving legacy PDF page positions and version checks. Approved catalogue responses declare available/default formats; the existing protected content endpoint selects EPUB/PDF by query parameter. Generated TypeScript/Dart DTOs remain aligned.

Publishing migration `002_title_lifecycle.sql` adds title tombstones, withdrawn review/publication statuses and creator/staff audit provenance. Title deletion atomically retires pending/live publication access while preserving catalogue metadata, immutable snapshots and reader history. OpenAPI and generated web/Dart contracts define deletion confirmation/concurrency proofs and review withdrawal.

### Shared titles and language-specific content

`catalog.titles` owns shared title name, description, authors and genre. `catalog.drafts.title_id` links each ebook/audiobook content draft to its title; a unique `(title_id, content_type, language_key)` index enforces one version per base language and type. Existing drafts are backfilled, preserving immutable publication snapshots and IDs. `publishing.deleted_works` retires parent aggregates; per-content markers and publication withdrawals preserve audit history. `media.jobs.audio_id` links validated recording derivatives; `reading.progress.position_seconds` stores per-publication listening position. See [the implemented model and limits](docs/development/TITLE_CONTENTS.md).
