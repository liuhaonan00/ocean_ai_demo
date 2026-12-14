package console

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// Issue a list request at the first response flush, while the export cursor is open.
type probeWriter struct {
	*httptest.ResponseRecorder
	probe func()
}

func (p *probeWriter) Flush() {
	p.ResponseRecorder.Flush()
	if p.probe != nil {
		p.probe()
		p.probe = nil
	}
}

func TestExportGrowth(t *testing.T) {
	if os.Getenv("OCEAN_TEST_EXPORT") != "1" {
		t.Skip("run make test-export for 100k rows")
	}
	f := newFixture(t)
	script, err := os.ReadFile("../../../scripts/seed-100k.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.write.Exec(string(script)); err != nil {
		t.Fatal(err)
	}
	f.checkCount(t, "SELECT count(*) FROM certificates WHERE tenant_id=1 AND id>1000000", 100000)
	var first [32]byte
	for run := 1; run <= 2; run++ {
		rec := &probeWriter{ResponseRecorder: httptest.NewRecorder()}
		if run == 1 {
			rec.probe = func() {
				start := time.Now()
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				req := httptest.NewRequestWithContext(ctx, "GET", "/api/v1/certificates?page_size=5", nil)
				req.Header.Set("X-Actor", alice)
				list := httptest.NewRecorder()
				f.handler.ServeHTTP(list, req)
				if list.Code != 200 {
					t.Fatalf("concurrent list: %d %s", list.Code, list.Body)
				}
				t.Logf("list during export: %v", time.Since(start))
			}
		}
		req := httptest.NewRequest("GET", "/api/v1/certificates/export?q=Load-&sort=learner_name&order=asc", nil)
		req.Header.Set("X-Actor", alice)
		start := time.Now()
		f.handler.ServeHTTP(rec, req)
		elapsed := time.Since(start)
		if rec.Code != 200 || rec.probe != nil || elapsed > 60*time.Second {
			t.Fatalf("export %d: %d %v", run, rec.Code, elapsed)
		}
		digest := sha256.Sum256(rec.Body.Bytes())
		if run == 1 {
			first = digest
		} else if digest != first {
			t.Fatal("unstable CSV order")
		}
		r := csv.NewReader(rec.Body)
		if _, err = r.Read(); err != nil {
			t.Fatal(err)
		}
		// Names repeat 100 times each. Certificate ID is the secondary sort key.
		for i := 0; i < 100000; i++ {
			row, err := r.Read()
			n := i/100 + (i%100)*1000
			if i < 100 {
				n += 1000
			}
			if err != nil || len(row) != 4 || row[0] != fmt.Sprintf("Load-%04d", i/100) ||
				row[1] != "Safety 101" || row[2] != fmt.Sprintf("E-LOAD-%06d", n) ||
				row[3] != fmt.Sprintf("2026-01-%02d", 2+n%28) {
				t.Fatalf("unexpected row %d: %v %v", i, row, err)
			}
		}
		if _, err = r.Read(); err != io.EOF {
			t.Fatal("unexpected trailing data", err)
		}
		t.Logf("export %d: 100000 rows in %v", run, elapsed)
	}
}
