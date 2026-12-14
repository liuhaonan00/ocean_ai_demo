# Ocean certificate admin console

I started this assessment on December 14, 2026 at 10:19 AM Beijing time (UTC+8).

## Quick start

With Go 1.26, Node.js 22.12+, npm, and Make installed, run the following command from the project root.

```sh
make start
```

Open [http://127.0.0.1:18086](http://127.0.0.1:18086).

The first start copies `demo.db.example` to `demo.db` if needed. Subsequent starts keep local changes. For a fresh manual run, use `make start DB_PATH="$(mktemp -d)/demo.db" PORT=18087` and open port 18087.

Choose an administrator in the UI or set the `X-Actor` header on requests to `/api/v1`. The server derives the tenant from this demo identity.

| Tenant | X-Actor | Time zone | Safety 101 course ID |
| --- | --- | --- | --- |
| East | `alice@east.test` | Australia/Sydney | 101 |
| West | `bob@west.test` | Australia/Perth | 201 |

See [sample HTTP requests](docs/api.http) and the [OpenAPI specification](docs/openapi.yaml).

## Reproduce A1–A7

Run these from the repository root. API tests use isolated copies of the seed database and require no running server.

```sh
make test
make test-race
make test-export
```

For detailed results by test name, run `(cd backend && go test -count=1 -v ./internal/console)`. The 100,000-row test runs separately with `make test-export`.

| Scenario | Reproduction and expected result | Automated check |
| --- | --- | --- |
| A1 · Isolation | As Bob, search and export Alex. Only W-000601 is visible. Read East certificate 501 or issue course 101 as Bob. Both requests return 404 and create no records. | TestTenantIsolation |
| A2 · Retries | As Alice, POST `{"course_id":101}` to `/api/v1/certificates/bulk-issue` with `Idempotency-Key: demo-1`. Replay in the same process. All 16 concurrent calls and a later retry return the same result, with one new certificate and one audit event. | TestRetryAndKeyConflict |
| A3 · Key conflict | Reuse the A2 key for course 102. Expect 409. Replay course 101 and confirm its original response is unchanged. | TestRetryAndKeyConflict |
| A4 · Eligibility | Inspect the first A2 result on fresh data. Learner 11 receives a certificate. Learners 12, 13 and 14 are skipped as incomplete, already certified and previously revoked, respectively. | TestRetryAndKeyConflict |
| A5 · Local dates | Search Alex as each actor. The UI shows 2026-01-11 00:30 in Sydney and 2026-01-10 21:30 in Perth. Sort by issue date and export. CSV dates use the local day, with ID breaking ties in the sort. | TestLocalDaysAndSearch |
| A6 · Large export | Follow the instructions below. Both files must have stable ordering and the list must respond during export. | TestExportGrowth |
| A7 · Revocation | As Alice, POST twice to `/api/v1/certificates/501/revoke`. The certificate stays revoked with one revocation event. The test also exercises eight concurrent requests. | TestIndependentBrowsersAndRevocation |

## Test CSV export with 100,000 certificates (A6)

### Run the automated test

```sh
make test-export
```

This command creates a temporary database, generates 100,000 certificates, and checks two exports for matching rows, stable ordering, and a 60-second limit per export. It also requests the certificate list during the first export. The test removes its database when it finishes. Running `make start` afterward still uses the default `demo.db`.

### Browse and export the data in the UI

To keep the generated data, run the following from the project root with the `sqlite3` CLI installed. This creates a separate `load.db` only if it does not already exist. If you already seeded it, skip directly to the start command.

```sh
if [ ! -e load.db ]; then
  cp demo.db.example load.db && sqlite3 -bail load.db < scripts/seed-100k.sql
fi
```

Start the app with the seeded database. Port 18088 lets the regular demo stay open.

```sh
make start DB_PATH=load.db PORT=18088
```

Open [Certificate Management](http://127.0.0.1:18088/#/certificates), select **East** (`alice@east.test`), and search for `Load-`. The list should show 100,000 matches. Sort by learner name and click **导出 CSV** to download all matching rows in the selected order.

Reuse the same start command on later runs. Keep `load.db` and its SQLite sidecar files out of Git.

## Limitations and remaining work

- The actor header is for local demonstration only. There is no production authentication.
- Idempotency responses live in one server process. Restarting loses replay history, and completed keys have no eviction policy. SQLite still prevents a second certificate for an enrollment. Revoked certificates cannot be reissued.
- The export benchmark measures the Go handler in process. Browser download times depend on the client and network. No production load test was performed.

See [AI interaction evidence](ai/completeness.md), [engineering decisions](ai/decision-log.md) and the [session index](ai/session-index.csv).
