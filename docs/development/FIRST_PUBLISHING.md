# First publishing milestone

Current title and audio extension: see [Titles and language-specific content](TITLE_CONTENTS.md) for the title/content model, supported ingress formats, audio runtime and verification.

Implemented on main: personal creator profile → saved book draft → cover and manuscript → durable conversion → complete preview → rights/free-terms acceptance → staff review → free Store → reader library → PDF reading and saved page progress. This is the first **web publishing slice**, not completion of every R1/Android release gate or the wider B5–B7 plans.

## Run locally

1. Install workspaces: `npm ci --ignore-scripts`.
2. Build the press: `npm run build --workspace @wolly/converter`; install FFmpeg/FFprobe for MP3/M4B audio processing and install Chromium with `npx puppeteer browsers install chrome`, or set `PUPPETEER_EXECUTABLE_PATH`.
3. Export the existing database/auth/email settings from `backend/go/.env.example`. Go does not load dotenv files automatically.
4. Run `make migrate`. Each domain owns its migration; applied migrations are checksummed and serialized. Back up an existing database before operational upgrades.
5. Export `WOLLY_PUBLISHING_ENABLED=1` and an **absolute** `WOLLY_CONVERTER_PATH` pointing to `services/converter/lib/cli.js`.
6. Run `make api` and, in a second terminal with the same database/converter settings, `make worker`.
7. Start Creator Hub (3001), Back Office (3002) and storefront/Web Reader (3000) with their existing npm workspace dev commands.

Staff activates creator mode in Users. The creator signs in to Creator Hub, saves a public profile and creates a title before uploading. Staff reviews submissions at `/publishing`. Readers find approved ebooks at `/reader/store`, add a free book to their library and open it. Changes are local; no automatic deployment or email provider change is implied.

`free_ebook_publishing` advertises configuration for this slice. Other domain-wide capabilities remain false because their full roadmap scope is incomplete. Global readiness remains 503. The API and worker are separate processes: queued work remains queued until a worker runs. Job status and errors are visible to the creator; worker restarts recover expired leases.

## Supported inputs and reading behavior

- New ebook uploads accept PDF and EPUB only. Previously published DOCX/Markdown/text conversions remain readable; the underlying converter retains those imports for its existing fixture corpus.
- MP3/M4B audiobooks: validated single-track audio, private originals and remuxed audio derivatives, creator/staff playback previews and approved Web Reader playback with saved seconds. See the audio limits in TITLE_CONTENTS.md.
- Direct PDF: unencrypted, valid PDFs with 1–500 pages. Scripts, forms and embedded files are rejected; page copies preserve layout while annotations/links are removed. No editable document or EPUB is invented from PDF.
- Direct EPUB: DRM-free containers with local manifest resources and an XHTML reading spine. Chapters and supported raster images are imported into sanitized reflowable EPUB and PDF derivatives. CSS, typography, links/navigation, interactive/fixed-layout elements and unsupported imagery may differ. The creator must inspect the entire preview and acknowledge warnings. The original EPUB is retained privately and never served as executable web content. Image-only EPUBs require a PDF upload.
- Source limit: 50 MiB. ZIP containers: 1,000 entries, 100 MiB expanded total, 30 MiB per entry; unsafe/duplicate/encrypted paths rejected. Covers: PNG/JPEG, 10 MiB, 100–10,000 pixels per dimension and at most 40 megapixels.
- Originals and derivatives are private PostgreSQL `bytea` assets, identified by random IDs and SHA-256. This avoids public upload directories and is suitable for the bounded first cohort. Move the media adapter to a private object store before scaling large catalogues; do not grant frontends database access.
- Conversion runs sequentially per worker with a 150-second deadline, bounded input/output, Node heap cap, at most three attempts and fenced four-minute leases. Multiple workers claim with `SKIP LOCKED`. Run workers as restricted service users/containers with resource limits; database/auth/mail credentials and Node options are removed from the converter environment. Chromium scripting and outbound resource requests are disabled during typesetting.
- The Web Reader renders EPUBs with reflowable pages and PDFs in a canvas, without the browser PDF toolbar. Position changes save automatically. EPUB text anchors survive font and viewport changes; PDF positions remain page-based. Progress is isolated per reader profile, delivery and publication revision. A new approved revision starts at page one.

## Model and ownership

Optional Series → Title → editorial edition → language edition → default ebook delivery → immutable conversion/release assets → frozen review → immutable publication revision. Stable distinct IDs are established now. The title UI now owns shared name/description/authors/genre and multiple ebook/audiobook language versions. Each content version has independent processing/review/publication state. Advanced editorial-edition management, alternate same-language productions and periodicals remain later work. Do not create one title for every translation when expanding these APIs.

`profiles` owns public creator profiles; `catalog` owns series/draft metadata; `media` owns private assets/jobs; `rights` owns append-only scoped creator declarations; `publishing` owns submissions, free agreement evidence, decisions, revisions and publication audits; `reading` owns library membership/progress. Consumer-owned ports are mapped only in `internal/app`. No domain reads another domain’s tables in production code.

Draft writes use versions. Changing title, author, description or language clears the current conversion pointer and requires a fresh upload; earlier originals/jobs remain immutable. A late job cannot replace a newer pointer. Pending submissions block title/file changes until a staff decision or an explicit creator withdrawal. Creator-profile changes do not mutate the submitted profile snapshot. Readiness is read-only and returns issues, warnings, version, preview hash and server-owned terms. Submission binds the exact source/cover/preview hashes, metadata/profile snapshots, scoped rights declaration and accepted terms version/hash/time. Only the free offer is enabled; paid requests fail explicitly.

Approval and publication supersession are one publishing transaction. Per-title locks coordinate metadata/upload/submission/decision operations; concurrent approvals cannot publish twice. Staff must record reasons and confirm rights checks for approval. A creator claim is separate from a staff decision, and neither creates a legal ownership certification. Rejection unlocks correction. A new submission/approval is required to update the live revision; existing readers continue to get the last approved snapshot while edits are private. Staff can suspend/restore a publication with version checks and an audit. Suspended books and disabled/deactivated creator accounts are excluded from discovery and new content requests. Loaded/downloaded copies cannot be recalled.

All endpoints derive creator, staff and reader identities from the existing separate authentication systems. Staff sessions cannot substitute for customer sessions. Foreign drafts/assets are denied. Library membership is required for full reading files; cover discovery still requires a customer session. Files are served through authorized, no-store routes with MIME, nosniff and byte ranges; no permanent public asset URLs are issued.

## Verification

- `GOCACHE=/tmp/wolly-go-cache WOLLY_TEST_DATABASE_URL=… go test -race ./backend/go/...` against a disposable database: migrations, isolation, stale writes/progress, frozen submissions, concurrent decisions, live/draft separation, visibility and creator-disable checks.
- `npm run test --workspace @wolly/converter`: corpus and private worker protocol tests for DOCX/Markdown/TXT/PDF/EPUB and unsafe imports. EPUBCheck/Poppler checks visibly skip if those external validators are absent; CI installs both.
- `npm run contracts:check`, `GOCACHE=/tmp/wolly-go-cache npm run check:boundaries`, API client tests, workspace typecheck/build, Flutter analysis/tests.
- `WOLLY_TEST_DATABASE_URL=… python3 scripts/smoke-publishing.py` requires a **fresh empty disposable database**, built web apps and Chromium. It starts/stops temporary API/worker/three web processes and verifies real profile/draft/upload/approval/reading plus direct PDF/EPUB processing, denied access, persistence, mobile-width layouts and browser runtime/hydration errors. It uses fake test email addresses and a private temporary development email outbox.

Purchase/subscription offers, payouts, organisations, household/minor policy, native content rendering, advanced series/translation editing, structured chapters/editor authoring, reader annotations/reviews, notification emails for review outcomes and production rollout/restore evidence remain outside this milestone. Generated Dart publishing DTOs keep the native wire contract aligned without claiming native feature delivery.

The [2026-11-26 reading room update](WEB_READER.md#epubpdf-reading-room--2026-11-26) adds the Apple Books-inspired web presentation, real EPUB rendering, appearance controls, chapter navigation and the additive EPUB progress migration.


## Title view, update and deletion

Creator Hub now exposes View, Edit and Delete actions for each title. View mode keeps metadata and uploads read-only; Edit enables changes, Save changes persists them with the existing metadata version, and Cancel editing restores the saved draft. New-title creation continues directly into editing/uploading. Unsaved metadata changes block review submission.

A pending submission can be explicitly withdrawn to edit. `POST /creator/titles/{id}/review-withdrawals` requires the expected draft version plus review ID/version. Withdrawal records a creator audit, changes the review to `withdrawn` and unlocks editing. Staff cannot approve that withdrawn review. An existing live publication stays unchanged while the creator edits and re-submits.

`DELETE /creator/titles/{id}` requires JSON containing the expected draft version, latest review ID/version, current publication ID/version and `confirmation: "DELETE"`. The UI fetches the current state and presents a modal confirmation, cancellation and a typed DELETE field. Stale draft/review/publication state returns 409 with a reload action; another creator receives 404. DELETE is allowlisted only for the Creator Hub title route and retains same-origin/identity checks.

Deletion is an active-use removal, not a physical purge of publishing evidence. One publishing transaction records the title tombstone, withdraws pending reviews and current publications, and writes a creator audit event. The title disappears from creator lists; creator detail/edit/upload/preview/cover routes reject it. New Store/library/content requests no longer expose its publication. Reader library/history entries remain as unavailable records. Submitted snapshots, rights declarations and private assets remain for audit; already loaded/downloaded copies cannot be recalled. Deleted publications cannot be restored with the staff suspension controls or approved from an old pending review. A repeated matching deletion is idempotent.

The publishing module owns additive migration `002_title_lifecycle.sql`, deleted-title state, creator/staff audit provenance and withdrawal statuses. Catalogue queries accept excluded IDs through a consumer-owned port, keeping deleted titles out of the 500-item active result without cross-domain table access. No account, reader history or series is deleted. The first release offers no undo or permanent data-erasure action.
