# Folio in Wolly

Folio turns a day of Ghanaian news into fiction for children, teens and adults.
The reader, the archive and browser likes use Wolly's versioned API. The original
[upstream revision](https://github.com/LuminLLC/folio/tree/cbfa8fca564fa54edee8c3602a93f7d323a39650) is also available locally in
`.local/folio` on the importing machine. Wolly owns the active source files.

## Local development

From the workspace root with Node 22.18+ and Go 1.26, run:

```sh
npm run dev -w @wolly/folio
```

Open http://127.0.0.1:3004 once the terminal says Folio is ready. This reuses a
Folio-enabled API on port 8084 or starts one with the ignored Wolly settings in
`.local/accounts.env`. Ctrl+C stops the processes this command started. The
publishing API on port 8080 can keep running separately.

For a new setup, configure Wolly's account and database settings in your shell
or `.local/accounts.env` and run `make migrate` with those variables exported.
Folio shares `WOLLY_DATABASE_URL` and owns the `folio` schema. The dev command
starts the API only. Scheduled work requires the separate worker below.

To use an existing Wolly API on another port, start that API with
`WOLLY_FOLIO_ENABLED=1` and set `WOLLY_API_ORIGIN` for the reader.
`npm start -w @wolly/folio` serves the reader alone and defaults to port 8080
for the API.

The browser receives public story fields only. The archive shows up to 400 editions. Browser likes are idempotent
per date, audience and visitor for 90 days.

## Scheduled work

In a separate worker shell export the database URL and either `GROQ_API_KEY`
or both `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_AI_TOKEN`. Optional overrides
are `GROQ_MODEL`, `CLOUDFLARE_MODEL` and `FOLIO_USER_AGENT`. Keep these settings
in an ignored server environment. Start the worker when ready to fetch news and
use the configured provider. Account email and conversion settings are independent.

```sh
WOLLY_FOLIO_ENABLED=1 make worker
```

To catch up after a missed schedule, export `WOLLY_FOLIO_ENABLED=1` and the
worker settings in the shell. From the workspace root run:

```sh
(cd backend/go && go run ./cmd/worker -folio-once ingest)
(cd backend/go && go run ./cmd/worker -folio-once generate)
```

These commands exit after one pass. The second uses today's UTC date and skips
editions that already exist. Review the job counts below for skipped editions.

For future scheduled editions, keep the worker running with a configured provider. It starts with the current UTC minute. The Go
worker schedules six [sources](docs/sources.md), checks known URL hashes before
enrichment, and stores articles in PostgreSQL. Each Node processor invocation
receives only its job input and applicable environment variables. Include
`services/folio` with the worker and set `WOLLY_FOLIO_PROCESSOR` to the absolute
path to `process.ts` when launching outside `backend/go`.

Children's, teen and adult editions run at 05:40, 05:50 and 06:00 UTC. Each uses
up to 40 articles from the prior 24 hours. The processor filters by audience
before prompting, retries once on validation problems, and withholds editions
with insufficient evidence or hard validation failures. Publication is unique
by UTC day and audience. Claims in `folio.job_runs` prevent duplicate processing
of a slot. An interrupted slot needs operator review. Ten consecutive errors
disable a source. At 03:00 UTC the worker clears article bodies older than
30 days and job history older than 14 days.

```sql
select job, scheduled_at, status, items_found, items_inserted, error
from folio.job_runs order by started_at desc limit 25;

select id, enabled, last_fetched_at, last_status, consecutive_failures
from folio.sources order by id;
```

An empty database displays the empty state until publication or import.
For a production handover, pause the old scheduler before starting the new
worker. Import existing editions and likes from a private database export,
preserving the story date, audience, visitor IDs and counts. Compare counts
per edition before switching traffic.

## Verify

```sh
npm test -w @wolly/folio -w @wolly/folio-processor
npm run contracts:check
npm run check:boundaries
go test ./backend/go/internal/folio
```

Set `WOLLY_TEST_DATABASE_URL` to a fresh disposable PostgreSQL database for
the pipeline test. It uses simulated HTTP feeds and completions, applies the
migration twice, and verifies all three editions, deduplication, the archive
and repeat likes. Use a dedicated test database separate from development.
