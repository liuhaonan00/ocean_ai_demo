package console

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestStudentFilters(t *testing.T) {
	f := newFixture(t)
	for _, tc := range []struct {
		query string
		n     int
		first string
	}{
		{"", 5, "Taylor Wu"},
		{"?course_id=101", 4, "Taylor Wu"},
		{"?course_id=101&status=INCOMPLETE", 1, "Jordan Chen"},
		{"?course_id=102&status=COMPLETED&q=chen", 1, "Jordan Chen"},
		{"?course_id=101&status=NOT_ENROLLED", 1, "Sam Park"},
		{"?status=NOT_ENROLLED", 0, ""},
		{"?page_size=1&page=2", 5, "Jordan Chen"},
	} {
		var res struct {
			Total   int
			Items   []learner
			Summary struct{ Learners, Enrollments, Completed int }
		}
		body := f.call(t, alice, "GET", "/learners"+tc.query, "", "", 200)
		if err := json.Unmarshal([]byte(body), &res); err != nil || res.Total != tc.n || res.Summary.Learners != 5 || res.Summary.Enrollments != 6 || res.Summary.Completed != 5 {
			t.Fatal(tc, body, err)
		}
		if tc.n > 0 && (len(res.Items) == 0 || res.Items[0].Name != tc.first) {
			t.Fatal(tc, body)
		}
		if tc.first == "Jordan Chen" && (len(res.Items[0].Courses) != 2 || res.Items[0].Completed != 1) {
			t.Fatal(body)
		}
	}
	if _, err := f.write.Exec("INSERT INTO learners(id,tenant_id,name) VALUES(90,1,'New learner')"); err != nil {
		t.Fatal(err)
	}
	if b := f.call(t, alice, "GET", "/learners?status=NOT_ENROLLED", "", "", 200); !strings.Contains(b, "New learner") || !strings.Contains(b, `"courses":[]`) {
		t.Fatal(b)
	}
	if b := f.call(t, alice, "GET", "/learners/14/enrollments", "", "", 200); !strings.Contains(b, "E-000502") || !strings.Contains(b, "REVOKED") {
		t.Fatal(b)
	}
	f.call(t, bob, "GET", "/learners/14/enrollments", "", "", 404)
	f.call(t, bob, "GET", "/learners?course_id=101", "", "", 404)
	f.call(t, alice, "GET", "/learners?status=invalid", "", "", 400)
	if b := f.call(t, alice, "GET", "/courses", "", "", 200); !strings.Contains(b, `"enrolled_count":4`) {
		t.Fatal(b)
	}
}

func TestAuditLogQueries(t *testing.T) {
	f := newFixture(t)
	for _, path := range []string{"/audit-logs", "/learners", "/learners/11/enrollments"} {
		f.call(t, "", "GET", path, "", "", 401)
	}
	for _, tc := range []struct {
		actor, query, serial string
		n                    int
	}{
		{alice, "?from=2026-01-11&to=2026-01-11", "E-000501", 1},
		{bob, "?from=2026-01-10&to=2026-01-10", "W-000601", 1},
		{bob, "?tenant_id=1&q=E-000501", "", 0},
		{alice, "?q=ivy&event=REVOKED", "E-000502", 1},
		{alice, "?q=E-000502&page=2&page_size=1", "E-000502", 2},
	} {
		body := f.call(t, tc.actor, "GET", "/audit-logs"+tc.query, "", "", 200)
		var res struct {
			Total int
			Items []auditEntry
		}
		if err := json.Unmarshal([]byte(body), &res); err != nil || res.Total != tc.n {
			t.Fatal(tc, body, err)
		}
		if tc.n > 0 && (len(res.Items) != 1 || res.Items[0].Serial != tc.serial || res.Items[0].Email != tc.actor) {
			t.Fatal(tc, body)
		}
	}
	for _, query := range []string{"?event=bad", "?from=2026-02-30", "?from=2026-01-02&to=2026-01-01", "?page_size=0"} {
		f.call(t, alice, "GET", "/audit-logs"+query, "", "", 400)
	}
	result := f.call(t, alice, "POST", bulk, "check-name", safety, 200)
	if !strings.Contains(result, "Taylor Wu") || !strings.Contains(result, "Ivy Lin") {
		t.Fatal(result)
	}
	if b := f.call(t, alice, "GET", "/audit-logs?q=Taylor", "", "", 200); !strings.Contains(b, `"event":"ISSUED"`) {
		t.Fatal(b)
	}
}
