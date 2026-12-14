package console

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type auditEntry struct {
	ID          int64  `json:"id"`
	At          string `json:"occurred_at"`
	Event       string `json:"event"`
	Name        string `json:"learner_name"`
	Course      string `json:"course_title"`
	Certificate int64  `json:"certificate_id"`
	Serial      string `json:"serial_number"`
	Email       string `json:"admin_email"`
}

func (a *App) auditLogs(c *gin.Context, who actor) (any, error) {
	page, size, err := pagination(c)
	if err != nil {
		return nil, err
	}
	from := ` FROM audit_logs a
        JOIN admins m ON m.id=a.admin_id AND m.tenant_id=a.tenant_id
        JOIN certificates c ON c.id=a.certificate_id AND c.tenant_id=a.tenant_id
        JOIN enrollments e ON e.id=c.enrollment_id AND e.tenant_id=a.tenant_id
        JOIN learners l ON l.id=e.learner_id AND l.tenant_id=a.tenant_id
        JOIN courses s ON s.id=e.course_id AND s.tenant_id=a.tenant_id
        WHERE a.tenant_id=?`
	args := []any{who.Tenant}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		from += " AND (instr(lower(l.name),lower(?))>0 OR instr(lower(c.serial_number),lower(?))>0)"
		args = append(args, q, q)
	}
	if event := c.Query("event"); event != "" {
		if event != "ISSUED" && event != "REVOKED" {
			return nil, invalid
		}
		from += " AND a.event=?"
		args = append(args, event)
	}
	zone, err := time.LoadLocation(who.Zone)
	if err != nil {
		return nil, err
	}
	start, end := c.Query("from"), c.Query("to")
	if end != "" && start > end {
		return nil, invalid
	}
	// Convert inclusive local dates to a half-open UTC range, including DST transition days.
	if start != "" {
		day, err := time.ParseInLocation(time.DateOnly, start, zone)
		if err != nil {
			return nil, invalid
		}
		from += " AND a.occurred_at>=?"
		args = append(args, day.UTC().Format(time.RFC3339))
	}
	if end != "" {
		day, err := time.ParseInLocation(time.DateOnly, end, zone)
		if err != nil {
			return nil, invalid
		}
		from += " AND a.occurred_at<?"
		args = append(args, day.AddDate(0, 0, 1).UTC().Format(time.RFC3339))
	}
	ctx := c.Request.Context()
	tx, err := a.read.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var total int
	if err = tx.QueryRowContext(ctx, "SELECT count(*)"+from, args...).Scan(&total); err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT a.id,a.occurred_at,a.event,l.name,s.title,c.id,c.serial_number,m.email`+
		from+" ORDER BY a.occurred_at DESC,a.id DESC LIMIT ? OFFSET ?", append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []auditEntry{}
	for rows.Next() {
		var x auditEntry
		if err = rows.Scan(&x.ID, &x.At, &x.Event, &x.Name, &x.Course, &x.Certificate, &x.Serial, &x.Email); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return gin.H{"timezone": who.Zone, "total": total, "page": page, "page_size": size, "items": items}, rows.Err()
}
