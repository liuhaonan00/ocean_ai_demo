I started this assessment on December 14, 2026 at 10:19 AM Beijing time (UTC+8).

With Go 1.26, Node.js 22.12+, npm, and Make installed, run the following command from the project root.

```sh
make start
```

Open [http://127.0.0.1:18086](http://127.0.0.1:18086).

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
