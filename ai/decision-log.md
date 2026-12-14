# Engineering decisions

The links point to numbered JSONL records. Each file starts with a session header on line 1. The [session index](session-index.csv) maps the session IDs to full Git hashes. The original exchanges are in Chinese.

## 1. Corrected the initial scope

The first request was for a project skeleton. Codex built a working read-only prototype too early. The candidate stopped the work and asked for a clean skeleton. Codex stopped the service and removed the prototype, installed packages and local database. The later implementation started from the skeleton.

- Session `01a27259-7845-7081-b57a-e2d40a09e3b7` · [scope correction and cleanup](sessions/01-setup.jsonl#L92-L98) · [commit output](sessions/01-setup.jsonl#L101-L105)
- Verify with `git show --stat f3213ed`. The backend and frontend contained placeholders at that point.

## 2. Chose a single-process idempotency cache

The initial design stored batch results in a SQLite table. The candidate proposed keeping request keys in memory, specified that a revoked certificate could not be reissued, and requested UTC storage with tenant time zones. The implementation shares a result for the same tenant, administrator and key. A different course under the same key returns 409. SQLite uniqueness protects the enrollment when separate browsers use different keys.

This keeps the demo self-contained. Restarting the process loses response replay, independent instances would not share keys, and successful entries have no eviction policy. Database uniqueness alone cannot replay the original response.

- Design session `01a27264-cc94-7c81-84f4-7014c0382ba6` · [proposal and revision](sessions/02-design.jsonl#L13-L27) · commits `d56a4bf`, `d06d4d1`
- API session `01a27271-a04e-7cd1-9a0a-68b2bd858d2d` · [test and race results](sessions/03-api.jsonl#L49) · commit `7cc19d9`
- Inspect [the cache](../backend/internal/console/idempotency.go) and [the retry, conflict, independent-browser and audit rollback tests](../backend/internal/console/api_test.go#L154).

## 3. Corrected a failing CSV assertion

The first run of TestLocalDaysAndSearch failed. The expected Go string contained literal backslash-n sequences where the CSV writer emitted line breaks. Codex corrected the test expectation and reran the tests. The test still compares the full CSV header, serial and local calendar date for both tenants.

- Session `01a27271-a04e-7cd1-9a0a-68b2bd858d2d` · [failure, inspection, edit and passing run](sessions/03-api.jsonl#L25-L31) · commit `7cc19d9`
- Verify with `cd backend && go test -count=1 ./internal/console -run '^TestLocalDaysAndSearch$'`.

## 4. Revised the console after reviewing the initial proposal

The initial single-page design focused on certificates. The candidate requested student enrollment filters, courses and audit history in the navigation. The revised console retained certificate management and added those views. Browser checks exposed an old course filter during an actor switch. The follow-up check confirmed that switching actors cleared the filter.

- Session `01a27271-d552-7c90-a8d2-4fff94950ba7` · [design feedback](sessions/04-console.jsonl#L11-L19) · [build and browser recheck](sessions/04-console.jsonl#L111-L114) · commit `07c701e`
- Check [student and audit API tests](../backend/internal/console/management_test.go) alongside the browser result.

## 5. Accepted separate workflows for automated and interactive export checks

The candidate asked whether running the export test followed by a normal startup would show 100,000 certificates. Codex explained that the test removes its temporary database and recommended a separate persistent load.db for UI checks. The candidate asked to document both workflows. This preserves the small default demo on subsequent starts.

- Session `01a27283-5890-7641-bd9c-91a92fdb8443` · [recommendation, acceptance and commit](sessions/06-export.jsonl#L8-L18) · commit `2ee7ed5`
- The [export test](../backend/internal/console/export_test.go) requests a list at the first CSV flush, checks the rows and compares both exports. The [verification run](sessions/01-setup.jsonl#L146-L149) in session `01a27259-7845-7081-b57a-e2d40a09e3b7` recorded 238.5 ms and 201.6 ms for 100,000 rows each, with a 96.2 ms list request. These are in-process test timings on the development machine.
