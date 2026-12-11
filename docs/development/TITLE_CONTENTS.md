# Titles and language-specific content

The Creator Hub now separates shared title metadata from the files distributed under it. A creator creates a title with a name, description, one to twenty author names and a genre. After saving it, they add ebook or audiobook content versions, each with its own description, language, cover, source upload, processing job and review/publication history.

A title may have one ebook and one audiobook in each language. English ebook + French ebook + English audiobook is valid; a second English ebook is rejected with `409 duplicate_content`, including concurrent additions and language edits. Language codes are parsed and normalized as BCP 47; uniqueness uses the base language, so `EN`, `eng`, `en-US` and `en-GB` occupy the same English slot. Regional/script variants do not create extra slots in this iteration. Revise an existing version by replacing its files. Add another content version for a different language; a published version's language cannot change.

## Supported files

- Ebooks: PDF and EPUB only at the publishing API and file chooser. Existing published DOCX/Markdown/text conversions remain readable. The underlying converter retains its historical conversion capabilities for its fixture corpus and future import work; those formats are no longer accepted for new ebook uploads.
- Audiobooks: MP3 and M4B containing a single supported MP3/AAC audio stream, up to 50 MiB and 24 hours. FFprobe validates the real container/codec/duration; FFmpeg remuxes the audio without re-encoding. MP3 releases use `audio/mpeg`; M4B releases use an MP4 audio container (`audio/mp4`). Embedded artwork, metadata, video and chapter markers are removed. This is single-track playback, not a chapter editor or a complete native/background/offline audio release.
- Each version needs its own PNG/JPEG cover. Existing 10 MiB cover and image dimension limits apply.
- Original uploads and immutable derivatives stay private in media-owned storage. Creator and staff previews and approved reader content support authenticated HTTP byte ranges; audio seeking does not expose public asset URLs.

Install `ffmpeg` (including `ffprobe`) on worker hosts in addition to Node and Chromium. Locally: `brew install ffmpeg`; Linux: install the distribution's `ffmpeg` package. CI installs it explicitly. Missing tools make audio processing fail visibly; an unprocessed recording cannot pass readiness or staff review.

## Lifecycle and consistency

The existing activation requirement remains: a verified account needs staff-enabled creator mode to publish. A title can be viewed, edited or deleted. Shared metadata edits increment every child draft's version. Changing shared name or author credits invalidates private processing pointers and requires fresh uploads. Content description/language changes also require re-upload. Approved snapshots remain unchanged until staff approves a new submission.

Each content version independently progresses through upload, processing, readiness, complete preview, rights and free-distribution terms, staff decision and immutable publication. Pending submissions lock their content; shared title edits require withdrawal of all pending child submissions first. Audio terms explicitly include recording/narrator permissions and bind the exact original/recording/cover hashes. Ebook agreement history is preserved.

Deletion requires typing DELETE and a fresh server-provided aggregate token. It atomically withdraws every live content version and pending review under the title. Staff submission evidence and reader history remain auditable; content already downloaded cannot be recalled. Parent and child advisory locks exclude concurrent file, submission and staff decision races. Catalog alone owns title/draft tables; publishing owns retirement markers and review/publication transactions.

The Store lists each approved language/format version with its format and language visible. Web Reader opens EPUB/PDF in the book room or audio in a player with speed controls and saved seconds. Library/progress remain scoped to reader profile, delivery and immutable publication. A new approved revision has independent progress. Flutter receives verified wire models; native publishing and audio UI are not enabled by these models.

## API and compatibility

- `GET/POST /api/v1/creator/works`: list/create shared title records.
- `GET/POST/DELETE /api/v1/creator/works/{id}`: view/edit/delete a title aggregate.
- `POST /api/v1/creator/works/{id}/contents`: add an ebook/audiobook language version.
- Existing `/creator/titles/{id}` workflow routes operate on a **content draft ID**, including metadata, uploads, readiness, preview, submission and withdrawal. These names are retained for compatibility; new title-level UI uses `/creator/works`.
- Shared names/authors must be changed through the title aggregate, not the content metadata endpoint. Ownership, creator activation, same-origin protections and optimistic versions apply to both layers.

Additive domain migrations backfill existing drafts into parent titles and ebook content. IDs, files and previously frozen review/publication snapshots are preserved. No database reset is required. `contracts/openapi/wolly.v1.json` defines the wire contract; generated TypeScript, runtime schemas and Dart DTOs move together.

Full series management, editorial-edition selection, alternate productions in the same language, narrator credits, chapter authoring and commerce remain separate roadmap work. Existing series/edition IDs are retained on migrated content; the new title form does not expose those advanced controls.

## Verification

Run `npm run contracts:check`, `npm run check:boundaries`, API-client tests, web typecheck/build, Go tests with a disposable PostgreSQL database, converter tests with Chromium/FFmpeg, and Flutter analyze/test. `scripts/smoke-publishing.py` requires a fresh disposable database and checks multiple authors/genre, duplicate language denial, PDF/EPUB/MP3/M4B processing, creator/staff previews, approval, EPUB/PDF reading controls, audio playback/seeking/resume, private metadata revisions and all-content deletion across three real web surfaces.
