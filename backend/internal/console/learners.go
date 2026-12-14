package console

import (
	"database/sql"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type learner struct {
	ID        int64    `json:"id"`
	Name      string   `json:"name"`
	Courses   []string `json:"courses"`
	Completed int      `json:"completed_count"`
}

type enrollmentDetail struct {
	Course      int64   `json:"course_id"`
	Title       string  `json:"course_title"`
	Completed   *string `json:"completed_at"`
	Certificate *int64  `json:"certificate_id"`
	Serial      *string `json:"serial_number"`
	Status      *string `json:"certificate_status"`
}

func (a *App) learners(c *gin.Context, who actor) (any, error) {
	page, size, err := pagination(c)
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	tx, err := a.read.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	from := " FROM learners l WHERE l.tenant_id=?"
	args := []any{who.Tenant}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		from += " AND instr(lower(l.name),lower(?))>0"
		args = append(args, q)
	}
	// Filter membership first. Selecting a course must not hide the learner's other enrollments.
	status := c.DefaultQuery("status", "ALL")
	if c.Query("course_id") != "" || status != "ALL" {
		from += " AND l.id "
		if status == "NOT_ENROLLED" {
			from += "NOT "
		}
		from += "IN (SELECT learner_id FROM enrollments WHERE tenant_id=?"
		args = append(args, who.Tenant)
		if raw := c.Query("course_id"); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id < 1 {
				return nil, invalid
			}
			var exists int
			if err = tx.QueryRowContext(ctx, "SELECT 1 FROM courses WHERE tenant_id=? AND id=?", who.Tenant, id).Scan(&exists); err != nil {
				return nil, err
			}
			from += " AND course_id=?"
			args = append(args, id)
		}
		switch status {
		case "ALL", "NOT_ENROLLED":
		case "COMPLETED":
			from += " AND completed_at IS NOT NULL"
		case "INCOMPLETE":
			from += " AND completed_at IS NULL"
		default:
			return nil, invalid
		}
		from += ")"
	}

	var total, students, enrolled, completed int
	if err = tx.QueryRowContext(ctx, "SELECT count(*)"+from, args...).Scan(&total); err != nil {
		return nil, err
	}
	if err = tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM learners WHERE tenant_id=?),
        count(*),count(completed_at) FROM enrollments WHERE tenant_id=?`, who.Tenant, who.Tenant).Scan(&students, &enrolled, &completed); err != nil {
		return nil, err
	}

	// Page distinct learners, then fetch course names in one join.
	rows, err := tx.QueryContext(ctx, `WITH roster AS (SELECT l.id,l.name,l.tenant_id`+from+`
        ORDER BY l.id LIMIT ? OFFSET ?)
        SELECT r.id,r.name,s.title,e.completed_at FROM roster r
        LEFT JOIN enrollments e ON e.tenant_id=r.tenant_id AND e.learner_id=r.id
        LEFT JOIN courses s ON s.id=e.course_id AND s.tenant_id=e.tenant_id
        ORDER BY r.id,s.id`, append(args, size, (page-1)*size)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []learner{}
	for rows.Next() {
		var id int64
		var name string
		var title, stamp sql.NullString
		if err = rows.Scan(&id, &name, &title, &stamp); err != nil {
			return nil, err
		}
		if len(items) == 0 || items[len(items)-1].ID != id {
			items = append(items, learner{ID: id, Name: name, Courses: []string{}})
		}
		l := &items[len(items)-1]
		if title.Valid {
			l.Courses = append(l.Courses, title.String)
		}
		if stamp.Valid {
			l.Completed++
		}
	}
	return gin.H{"items": items, "total": total, "page": page, "page_size": size,
		"summary": gin.H{"learners": students, "enrollments": enrolled, "completed": completed}}, rows.Err()
}

func (a *App) enrollments(c *gin.Context, who actor) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	var name string
	if err = a.read.QueryRowContext(ctx, "SELECT name FROM learners WHERE tenant_id=? AND id=?", who.Tenant, id).Scan(&name); err != nil {
		return nil, err
	}
	rows, err := a.read.QueryContext(ctx, `SELECT s.id,s.title,e.completed_at,c.id,c.serial_number,c.status
        FROM enrollments e JOIN courses s ON s.id=e.course_id AND s.tenant_id=e.tenant_id
        LEFT JOIN certificates c ON c.enrollment_id=e.id AND c.tenant_id=e.tenant_id
        WHERE e.tenant_id=? AND e.learner_id=? ORDER BY s.id`, who.Tenant, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []enrollmentDetail{}
	for rows.Next() {
		var x enrollmentDetail
		if err = rows.Scan(&x.Course, &x.Title, &x.Completed, &x.Certificate, &x.Serial, &x.Status); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return gin.H{"learner_id": id, "learner_name": name, "timezone": who.Zone, "items": items}, rows.Err()
}
