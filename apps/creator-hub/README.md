# Creator Hub

Independent Next.js app on port 3001. Authentication uses the existing reader/creator Wolly account. Staff activates creator mode; the hub never grants itself creator permission.

The home workspace provides public creator profile setup, optional series, persistent book drafts with explicit View/Edit/Save/Cancel/Delete actions, metadata, cover/manuscript upload (DOCX/Markdown/TXT/PDF/EPUB), processing status/errors, complete private PDF preview, readiness/rights/free terms and submission. Staff decisions and published status are shown alongside private corrections. Pending submissions can be withdrawn to edit; confirmed deletion removes active titles and withdraws live editions while retaining publication records. See [first publishing setup and limits](../../docs/development/FIRST_PUBLISHING.md).

Run `npm run dev --workspace @wolly/creator-hub` after configuring/running Go API and worker. `WOLLY_API_ORIGIN` is server-only. UI features live in `src/features/`; app-scoped same-origin proxies forward only the documented contract. No frontend database, browser auth token or legacy imports are used.

Titles now have shared name, description, authors and genre plus independently reviewed ebook/audiobook language versions. New ebook uploads accept PDF/EPUB; audio accepts MP3/M4B. See [title/content setup and behavior](../../docs/development/TITLE_CONTENTS.md).
