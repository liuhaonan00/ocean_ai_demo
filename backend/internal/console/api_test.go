package console

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

const (
	alice  = "alice@east.test"
	bob    = "bob@west.test"
	bulk   = "/certificates/bulk-issue"
	safety = `{"course_id":101}`
)

type fixture struct {
	*App
	handler http.Handler
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	gin.SetMode(gin.TestMode)
	data, err := os.ReadFile("../../../demo.db.example")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "demo.db")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	app, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	return fixture{app, app.Router()}
}

func (f fixture) call(t *testing.T, actor, method, path, key, body string, want int) string {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
	if actor != "" {
		req.Header.Set("X-Actor", actor)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Errorf("%s %s: got %d want %d: %.200s", method, path, rec.Code, want, rec.Body.String())
	}
	return rec.Body.String()
}

func (f fixture) checkCount(t *testing.T, query string, want int) {
	t.Helper()
	var n int
	if err := f.read.QueryRow(query).Scan(&n); err != nil || n != want {
		t.Fatalf("%s: got %d want %d (%v)", query, n, want, err)
	}
}

func TestTenantIsolation(t *testing.T) {
	f := newFixture(t)
	actors := f.call(t, "", "GET", "/actors", "", "", 200)
	if !strings.Contains(actors, alice) || !strings.Contains(actors, bob) {
		t.Fatal(actors)
	}
	for _, who := range []string{"", "unknown"} {
		f.call(t, who, "GET", "/courses", "", "", 401)
	}
	courses := f.call(t, alice, "GET", "/courses", "", "", 200)
	if !strings.Contains(courses, `"completed_count":3,"eligible_count":1`) || strings.Contains(courses, `"id":201`) {
		t.Fatal(courses)
	}
	for _, path := range []string{"/certificates", "/certificates/export"} {
		data := f.call(t, bob, "GET", path+"?tenant_id=1&q=Alex", "", "", 200)
		if strings.Contains(data, "E-000501") || !strings.Contains(data, "W-000601") {
			t.Fatal(data)
		}
	}
	missing := f.call(t, bob, "GET", "/certificates/9999", "", "", 404)
	if x := f.call(t, bob, "GET", "/certificates/501", "", "", 404); x != missing {
		t.Fatal(x)
	}
	f.call(t, bob, "POST", "/certificates/501/revoke", "", "", 404)
	f.call(t, bob, "POST", bulk, "other", safety, 404)
	f.checkCount(t, "SELECT count(*) FROM certificates", 6)
	f.checkCount(t, "SELECT count(*) FROM audit_logs", 8)
}

func TestLocalDaysAndSearch(t *testing.T) {
	f := newFixture(t)
	for _, tc := range []struct{ actor, date, serial string }{{alice, "2026-01-11", "E-000501"}, {bob, "2026-01-10", "W-000601"}} {
		got := f.call(t, tc.actor, "GET", "/certificates/export?q=%20aLex%20", "", "", 200)
		if got != "learner_name,course_title,serial_number,issue_date\nAlex Lee,Safety 101,"+tc.serial+","+tc.date+"\n" {
			t.Fatal(got)
		}
	}
	// 502 is earlier than 501 in UTC, but both were issued on the same Sydney date.
	// Check the ID tie break separately from chronological order on the same day.
	if _, err := f.write.Exec("UPDATE certificates SET issued_at='2026-01-10T13:05:00Z' WHERE id=502"); err != nil {
		t.Fatal(err)
	}
	data := f.call(t, alice, "GET", "/certificates?sort=issue_date&order=asc&page=1&page_size=1", "", "", 200)
	if !strings.Contains(data, "E-000501") || !strings.Contains(data, `"total":3`) {
		t.Fatal(data)
	}
	data = f.call(t, alice, "GET", "/certificates/export?sort=issue_date&order=asc", "", "", 200)
	rows, err := csv.NewReader(strings.NewReader(data)).ReadAll()
	if err != nil || len(rows) != 4 || rows[1][2] != "E-000501" || rows[2][3] != "2026-01-11" || rows[3][3] != "2026-07-10" {
		t.Fatal(data, err)
	}
	for _, q := range []string{"q=%25", "q=_", "page=1000"} {
		if x := f.call(t, alice, "GET", "/certificates?"+q, "", "", 200); !strings.Contains(x, `"items":[]`) {
			t.Fatal(x)
		}
	}
	for _, q := range []string{"page_size=101", "page=0", "order=bad", "sort=unknown"} {
		f.call(t, alice, "GET", "/certificates?"+q, "", "", 400)
	}
	for _, body := range []string{"", `{"course_id":0}`, safety + safety, `{"course_id":101,"tenant_id":2}`} {
		f.call(t, alice, "POST", bulk, "bad", body, 400)
	}
	f.call(t, alice, "POST", bulk, "", safety, 400)
}

func concurrent(n int, call func(int) string) []string {
	out := make([]string, n)
	start := make(chan struct{})
	var group sync.WaitGroup
	for i := range n {
		group.Go(func() { <-start; out[i] = call(i) })
	}
	close(start)
	group.Wait()
	return out
}

func TestRetryAndKeyConflict(t *testing.T) {
	f := newFixture(t)
	responses := concurrent(16, func(i int) string { return f.call(t, alice, "POST", bulk, "same", safety, 200) })
	first := responses[0]
	for _, r := range responses {
		if r != first {
			t.Fatal("concurrent results differ")
		}
	}
	var result issueResult
	if err := json.Unmarshal([]byte(first), &result); err != nil || result.Summary != (counts{Issued: 1, Skipped: 3}) || len(result.Results) != 4 {
		t.Fatal(first, err)
	}
	for i, reason := range []string{"", "INCOMPLETE", "ALREADY_CERTIFIED", "PREVIOUSLY_REVOKED"} {
		if result.Results[i].Reason != reason || result.Results[i].Learner != int64(i+11) {
			t.Fatal(first)
		}
	}
	f.call(t, alice, "POST", bulk, "same", `{"course_id":102}`, 409)
	if replay := f.call(t, alice, "POST", bulk, "same", `{ "course_id" : 101 }`, 200); replay != first {
		t.Fatal(replay)
	}
	f.checkCount(t, "SELECT count(*) FROM certificates", 7)
	f.checkCount(t, "SELECT count(*) FROM audit_logs", 9)
	f.call(t, bob, "POST", bulk, "same", `{"course_id":201}`, 200)
}

func TestIndependentBrowsersAndRevocation(t *testing.T) {
	f := newFixture(t)
	results := concurrent(8, func(i int) string { return f.call(t, alice, "POST", bulk, fmt.Sprint(i), safety, 200) })
	if strings.Count(strings.Join(results, ""), `"outcome":"issued"`) != 1 {
		t.Fatal(results)
	}
	f.checkCount(t, "SELECT count(*) FROM certificates WHERE enrollment_id=1001", 1)
	f.checkCount(t, "SELECT count(*) FROM audit_logs WHERE event='ISSUED'", 7)
	revocations := concurrent(8, func(i int) string { return f.call(t, alice, "POST", "/certificates/501/revoke", "", "", 200) })
	for _, r := range revocations {
		if r != revocations[0] || !strings.Contains(r, `"status":"REVOKED"`) {
			t.Fatal(r)
		}
	}
	if r := f.call(t, alice, "GET", "/certificates/501", "", "", 200); r != revocations[0] {
		t.Fatal(r)
	}
	f.checkCount(t, "SELECT count(*) FROM audit_logs WHERE certificate_id=501 AND event='REVOKED'", 1)
	if r := f.call(t, alice, "POST", bulk, "after-revoke", safety, 200); strings.Count(r, "PREVIOUSLY_REVOKED") != 2 {
		t.Fatal(r)
	}
	f.checkCount(t, "SELECT count(*) FROM certificates", 7)
}

func TestAuditFailureRollsBackAndKeyCanRetry(t *testing.T) {
	f := newFixture(t)
	if _, err := f.write.Exec(`CREATE TRIGGER block_audit BEFORE INSERT ON audit_logs BEGIN SELECT RAISE(ABORT,'test failure'); END`); err != nil {
		t.Fatal(err)
	}
	f.call(t, alice, "POST", bulk, "retry", safety, 500)
	f.call(t, alice, "POST", "/certificates/501/revoke", "", "", 500)
	f.checkCount(t, "SELECT count(*) FROM certificates WHERE enrollment_id=1001", 0)
	f.checkCount(t, "SELECT count(*) FROM certificates WHERE id=501 AND status='ACTIVE'", 1)
	if _, err := f.write.Exec("DROP TRIGGER block_audit"); err != nil {
		t.Fatal(err)
	}
	f.call(t, alice, "POST", bulk, "retry", safety, 200)
	f.checkCount(t, "SELECT count(*) FROM certificates WHERE enrollment_id=1001", 1)
}
