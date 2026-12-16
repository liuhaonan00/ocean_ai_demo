package console

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type outcome struct {
	Name        string `json:"learner_name"`
	Learner     int64  `json:"learner_id"`
	Outcome     string `json:"outcome"`
	Reason      string `json:"reason,omitempty"`
	Certificate int64  `json:"certificate_id,omitempty"`
	Serial      string `json:"serial_number,omitempty"`
}

type counts struct {
	Issued  int `json:"issued"`
	Skipped int `json:"skipped"`
	Failed  int `json:"failed"`
}

type issueResult struct {
	Course  int64     `json:"course_id"`
	Summary counts    `json:"summary"`
	Results []outcome `json:"results"`
}

func (a *App) bulkIssue(c *gin.Context, who actor) (any, error) {
	values := c.Request.Header.Values("Idempotency-Key")
	if len(values) != 1 {
		return nil, invalid
	}
	key := strings.TrimSpace(values[0])
	if key == "" || len(key) > 128 {
		return nil, invalid
	}
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	var body map[string]int64
	if dec.Decode(&body) != nil || len(body) != 1 || body["course_id"] < 1 || dec.Decode(new(any)) != io.EOF {
		return nil, invalid
	}
	courseID := body["course_id"]
	ctx := c.Request.Context()
	return a.batches.run(ctx, batchKey{who.Tenant, who.ID, key}, courseID, func() (*issueResult, error) {
		// A disconnected client can retry without cancelling a shared operation.
		work, cancel := context.WithTimeout(context.WithoutCancel(ctx), 60*time.Second)
		defer cancel()
		return a.issue(work, who, courseID)
	})
}

type enrollment struct {
	id, learner  int64
	name, reason string
}

func roster(ctx context.Context, tx *sql.Tx, tenant, courseID int64) ([]enrollment, error) {
	rows, err := tx.QueryContext(ctx, `SELECT e.id,e.learner_id,l.name,
        CASE WHEN e.completed_at IS NULL THEN 'INCOMPLETE'
             WHEN c.status='REVOKED' THEN 'PREVIOUSLY_REVOKED'
             WHEN c.id IS NOT NULL THEN 'ALREADY_CERTIFIED'
             ELSE '' END
        FROM enrollments e JOIN learners l ON l.tenant_id=e.tenant_id AND l.id=e.learner_id
        LEFT JOIN certificates c ON c.tenant_id=e.tenant_id AND c.enrollment_id=e.id
        WHERE e.tenant_id=? AND e.course_id=? ORDER BY e.id`, tenant, courseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []enrollment
	for rows.Next() {
		var item enrollment
		if err = rows.Scan(&item.id, &item.learner, &item.name, &item.reason); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func audit(ctx context.Context, tx *sql.Tx, who actor, id int64, event, stamp string) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO audit_logs(tenant_id,certificate_id,admin_id,event,occurred_at)
        VALUES(?,?,?,?,?)`, who.Tenant, id, who.ID, event, stamp)
	return err
}

func (a *App) issue(ctx context.Context, who actor, courseID int64) (*issueResult, error) {
	tx, err := a.write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var code string
	err = tx.QueryRowContext(ctx, `SELECT t.code FROM courses s JOIN tenants t ON s.tenant_id=t.id
        WHERE s.tenant_id=? AND s.id=?`, who.Tenant, courseID).Scan(&code)
	if err != nil {
		return nil, err
	}
	// Read eligibility after acquiring the writer slot. This holds it longer,
	// but no other writer can change completion or certificate status between
	// the check and issuance. Later completions need a new batch.
	items, err := roster(ctx, tx, who.Tenant, courseID)
	if err != nil {
		return nil, err
	}
	result := &issueResult{Course: courseID, Results: make([]outcome, 0, len(items))}
	stamp := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		x := outcome{Name: item.name, Learner: item.learner, Outcome: "skipped", Reason: item.reason}
		if item.reason == "" {
			x, err = issueOne(ctx, tx, who, item, code, stamp)
			if err != nil {
				return nil, err
			}
		}
		switch x.Outcome {
		case "issued":
			result.Summary.Issued++
		case "skipped":
			result.Summary.Skipped++
		case "failed":
			result.Summary.Failed++
		}
		result.Results = append(result.Results, x)
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}

func issueOne(ctx context.Context, tx *sql.Tx, who actor, item enrollment, code, stamp string) (outcome, error) {
	x := outcome{Name: item.name, Learner: item.learner}
	serial := fmt.Sprintf("%.1s-%X", code, randBytes())
	if _, err := tx.ExecContext(ctx, "SAVEPOINT learner"); err != nil {
		return x, err
	}
	var id int64
	err := tx.QueryRowContext(ctx, `INSERT INTO certificates(tenant_id,enrollment_id,serial_number,issued_at,status)
        VALUES(?,?,?,?,'ACTIVE') ON CONFLICT(tenant_id,enrollment_id) DO NOTHING RETURNING id`,
		who.Tenant, item.id, serial, stamp).Scan(&id)
	var se *sqlite.Error
	switch {
	case errors.Is(err, sql.ErrNoRows):
		x.Outcome, x.Reason = "skipped", "ALREADY_CERTIFIED"
	case errors.As(err, &se) && se.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE:
		if _, err = tx.ExecContext(ctx, "ROLLBACK TO learner"); err != nil {
			return x, err
		}
		x.Outcome, x.Reason = "failed", "SERIAL_CONFLICT"
	case err != nil:
		return x, err
	default:
		// An audit failure must abort the entire batch, not just this learner.
		if err = audit(ctx, tx, who, id, "ISSUED", stamp); err != nil {
			return x, err
		}
		x.Outcome, x.Serial, x.Certificate = "issued", serial, id
	}
	_, err = tx.ExecContext(ctx, "RELEASE learner")
	return x, err
}

func randBytes() []byte {
	var buf [10]byte
	rand.Read(buf[:])
	return buf[:]
}

func (a *App) revoke(c *gin.Context, who actor) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	tx, err := a.write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	stamp := time.Now().UTC().Format(time.RFC3339)
	result, err := tx.ExecContext(ctx, `UPDATE certificates SET status='REVOKED',revoked_at=?
        WHERE tenant_id=? AND id=? AND status='ACTIVE'`, stamp, who.Tenant, id)
	if err != nil {
		return nil, err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if changed == 1 {
		if err = audit(ctx, tx, who, id, "REVOKED", stamp); err != nil {
			return nil, err
		}
	}
	x, err := findDetail(ctx, tx, who, id)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return x, nil
}
