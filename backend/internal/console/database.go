package console

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"modernc.org/sqlite"
)

type App struct {
	read, write *sql.DB
	batches     batchCache
}

// Both sorting and export use the tenant calendar, independent of the host timezone.
func init() {
	var zones sync.Map
	sqlite.MustRegisterDeterministicScalarFunction("local_day", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		stamp, ok := args[0].(string)
		if !ok {
			return nil, errors.New("invalid timestamp")
		}
		zone, ok := args[1].(string)
		if !ok || zone == "" {
			return nil, errors.New("invalid tenant timezone")
		}
		loc, found := zones.Load(zone)
		if !found {
			tz, err := time.LoadLocation(zone)
			if err != nil {
				return nil, err
			}
			loc, _ = zones.LoadOrStore(zone, tz)
		}
		t, err := time.Parse(time.RFC3339, stamp)
		if err != nil {
			return nil, err
		}
		return t.In(loc.(*time.Location)).Format(time.DateOnly), nil
	})
}

func Open(path string) (*App, error) {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	if strings.HasSuffix(path, ".example") {
		return nil, errors.New("copy the template to demo.db first")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	u := url.URL{Scheme: "file", Path: abs}
	dsn := u.String() + "?mode=rw&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	// BEGIN IMMEDIATE acquires SQLite's writer slot before the first query.
	// The single write connection queues local writers in the pool. Lists
	// and exports use the separate read pool and never request that slot.
	w, err := sql.Open("sqlite", dsn+"&_txlock=immediate")
	if err != nil {
		return nil, err
	}
	w.SetMaxOpenConns(1)
	var mode string
	if err = w.QueryRow("PRAGMA journal_mode=WAL").Scan(&mode); err != nil || mode != "wal" {
		w.Close()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("unexpected journal mode %s", mode)
	}
	// Index the learner side of the enrollment join for paged rosters on large demo databases.
	if _, err = w.Exec(`CREATE INDEX IF NOT EXISTS enrollments_by_learner
		ON enrollments(tenant_id, learner_id, course_id)`); err != nil {
		w.Close()
		return nil, err
	}
	r, err := sql.Open("sqlite", dsn+"&_pragma=query_only(1)")
	if err != nil {
		w.Close()
		return nil, err
	}
	r.SetMaxOpenConns(8)
	app := &App{read: r, write: w, batches: batchCache{entries: make(map[batchKey]*batch)}}
	var count int
	if err = r.QueryRow("SELECT count(*) FROM tenants").Scan(&count); err != nil {
		app.Close()
		return nil, err
	}
	return app, nil
}

func (a *App) Close() { a.read.Close(); a.write.Close() }
