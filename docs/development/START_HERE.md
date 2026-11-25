# Start rebuilding Wolly

Development now happens on `main`, which includes the Go rebuild, persistent customer/staff authentication, the Web Reader/Store foundation and back-office customer administration. See the [workspace guide](WORKSPACE.md) and [verification record](VERIFICATION.md) for current scope and commands. The initial B1/B2 sequence below records the plan reviewed on 15 November 2026 at baseline `54ffe9d`; check completed slices before choosing new work.

## First, run the existing foundation

From the repository root, install dependencies if needed with `npm ci --ignore-scripts`, then use two terminals:

```
make api
```

```
npm run dev --workspace @wolly/creator-hub
```

Open `http://localhost:3001`. It should show API connectivity and disabled business capabilities. `GET http://127.0.0.1:8080/api/v1/health/live` returns 200; business readiness at `/api/v1/health/ready` deliberately returns 503. That is the current honest state, not a login or database failure.

Before feature work, run `make test` and `make check`. Tests are evidence only for implemented behavior; successful scaffold tests do not establish product readiness. All ongoing work stays on the user-authorised `main` branch.

## First implementation slice: B1a — persistent database foundation

**Outcome:** the Go API can connect to a local PostgreSQL database, run explicit versioned migrations and report real dependency health, without claiming the application is ready for business traffic.

1. Provision a local PostgreSQL instance. The repository includes Compose setup: copy `infra/local/.env.example` to `infra/local/.env`, choose a local password, then `make infra-up`. Docker must be installed/running; an existing developer PostgreSQL instance is also acceptable. Never use production data/credentials.
2. Add validated database configuration, a bounded connection pool and dependency injection at the Go composition root. Keep database credentials out of logs. Do not put SQL/client SDKs in the frontend apps.
3. Implement a reproducible migration command with a documented version ledger, transactional failure handling and safe concurrent-run behavior. Begin with the minimum operational schema needed to establish this mechanism; domain tables land with their owning features. Do not implement the entire proposed catalog/account/subscription schema in one migration just to populate the folder tree.
4. Make dependency diagnostics truthful. Distinguish database connectivity from overall business readiness: a successful DB ping must not enable unavailable authentication/jobs/product capabilities. Update the implemented OpenAPI/client error contracts when responses change.
5. Verify against real local PostgreSQL: clean migration, rerun without duplicates, restart with records retained, a failed transaction without partial state, and unavailable DB with bounded timeout/clear diagnostics. Run Go tests/vet, contract drift/boundary checks and affected client checks.

**Done:** another developer can follow documented commands from a clean database and reproduce those results. No accounts, login screens, payment handlers or catalog CRUD are required to complete this slice. Record commands, observed results and unresolved environment constraints; never substitute mocks for the database acceptance checks.

Historical first-slice request (B1a is now implemented):

> Implement B1a from docs/development/START_HERE.md on main. Add PostgreSQL configuration/connectivity and a safe versioned migration command, with real PostgreSQL acceptance tests. Preserve unavailable business readiness until its actual dependencies are implemented. Update OpenAPI and affected clients when wire responses change. Explain the Go packages, errors, SQL connections and transactions as we use them. Do not implement authentication, catalog or payment features in this slice.

## Next: B1b and B2a — the first signed-in journey

Before account flows depend on asynchronous email/OTP, complete the required B1 audit/idempotency/outbox and worker infrastructure with an inspectable local email adapter. This can be split into small persistence-backed tasks; do not label the current idle worker a durable queue.

Then build a narrow, complete identity slice:

- Backend owns registration, credential verification, session creation/revocation and a protected current-user/account response. Choose and document the first supported sign-in method, initially email/password from the retained requirements; recovery/verification and abuse controls must accompany user-facing activation. Remaining retained methods stay tracked and unmigrated until implemented.
- Registration creates the User, personal account, owner membership and default reader profile transactionally. Creator capability is independently enrolled; an ordinary signup cannot grant creator/staff permissions through editable fields.
- Creator Hub web proves registration/sign-in/session restore/sign-out and denied protected access. Its same-origin proxy must add the required cookie/CSRF/origin handling before exposing mutations; browser credentials are not stored in localStorage.
- Android proves the same identity through its supported secure mobile-token/session flow before calling mobile sign-in complete. Restricted household ProfileSessions arrive at their own later gate; do not put owner credentials on dependent devices.
- Staff access is independently bootstrapped/permission-checked. A reader is denied staff actions; role/profile/account IDs supplied by a client are never proof of authority. All domain commands retain their resource-level checks beyond HTTP middleware.

**Done:** register → sign in → retrieve the authorised personal account/default profile → sign out → protected request denied. Test expired/replayed/revoked sessions, foreign account/profile selection and privilege escalation. This is a B2 slice, not completion of the full authentication programme (phone/magic link/OIDC, organisation teams, MFA, restricted profiles and recovery have explicit remaining scope).

## First product outcome after identity

Deliver one authorised free ebook through creator draft/submission → independent staff review → Android discovery/read/resume. Use approved fixtures and explicit rights; progress belongs to the selected reader profile. This is R1 and draws on B3–B7, rather than requiring every backend feature before any useful reading can be tested. R2 then proves free audio, R3 paid lifetime access, R4 publishers, R5 households/minors, R6 sponsored reading and R7 monthly packages.

Each feature slice includes its creator/reader/staff states, relevant web/mobile/API behavior and denial/recovery evidence. Port original screens deliberately from `legacy/`; do not reintroduce direct cloud/database calls. Keep unsupported capabilities disabled until their complete journey passes.
