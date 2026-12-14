package console

import (
	"context"
	"database/sql"
	"encoding/csv"
	"math"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type actorInfo struct {
	Email    string `json:"email"`
	Code     string `json:"tenant_code"`
	Timezone string `json:"timezone"`
}

func (a *App) actors(c *gin.Context) {
	rows, err := a.read.QueryContext(c.Request.Context(), `SELECT a.email,t.code,t.timezone FROM admins a
        JOIN tenants t ON a.tenant_id=t.id ORDER BY t.code,a.email`)
	if err != nil {
		fail(c, err)
		return
	}
	defer rows.Close()
	items := []actorInfo{}
	for rows.Next() {
		var x actorInfo
		if err = rows.Scan(&x.Email, &x.Code, &x.Timezone); err != nil {
			fail(c, err)
			return
		}
		items = append(items, x)
	}
	if err = rows.Err(); err != nil {
		fail(c, err)
		return
	}
	c.JSON(200, items)
}

type course struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Enrolled  int    `json:"enrolled_count"`
	Completed int    `json:"completed_count"`
	Eligible  int    `json:"eligible_count"`
}

func (a *App) courses(c *gin.Context, who actor) (any, error) {
	rows, err := a.read.QueryContext(c.Request.Context(), `
        SELECT s.id,s.title,count(e.id),count(e.completed_at),
               count(CASE WHEN e.completed_at IS NOT NULL AND c.id IS NULL THEN 1 END)
        FROM courses s
        LEFT JOIN enrollments e ON e.tenant_id=s.tenant_id AND e.course_id=s.id
        LEFT JOIN certificates c ON c.tenant_id=e.tenant_id AND c.enrollment_id=e.id
        WHERE s.tenant_id=? GROUP BY s.id ORDER BY s.id`, who.Tenant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []course{}
	for rows.Next() {
		var x course
		if err = rows.Scan(&x.ID, &x.Title, &x.Enrolled, &x.Completed, &x.Eligible); err != nil {
			return nil, err
		}
		items = append(items, x)
	}
	return items, rows.Err()
}

type certificate struct {
	ID      int64  `json:"id"`
	Serial  string `json:"serial_number"`
	Learner string `json:"learner_name"`
	Course  string `json:"course_title"`
	Issued  string `json:"issued_at"`
	Status  string `json:"status"`
}

type detail struct {
	certificate
	Timezone string  `json:"timezone"`
	Revoked  *string `json:"revoked_at"`
}

const fields = "c.id,c.serial_number,l.name,s.title,c.issued_at,c.status"
const source = `
    FROM certificates c
    JOIN enrollments e ON e.tenant_id=c.tenant_id AND e.id=c.enrollment_id
    JOIN learners l ON l.tenant_id=e.tenant_id AND l.id=e.learner_id
    JOIN courses s ON s.tenant_id=e.tenant_id AND s.id=e.course_id
    WHERE c.tenant_id=?`

type rowQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func findDetail(ctx context.Context, q rowQuery, who actor, id int64) (detail, error) {
	x := detail{Timezone: who.Zone}
	err := q.QueryRowContext(ctx, "SELECT "+fields+",c.revoked_at"+source+" AND c.id=?", who.Tenant, id).
		Scan(&x.ID, &x.Serial, &x.Learner, &x.Course, &x.Issued, &x.Status, &x.Revoked)
	return x, err
}

func (a *App) detail(c *gin.Context, who actor) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	return findDetail(c.Request.Context(), a.read, who, id)
}

type filter struct {
	from, order string
	args        []any
}

func parseFilter(c *gin.Context, who actor) (filter, error) {
	f := filter{from: source, args: []any{who.Tenant}}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		f.from += " AND (instr(lower(l.name),lower(?))>0 OR instr(lower(c.serial_number),lower(?))>0)"
		f.args = append(f.args, q, q)
	}
	// Only these fixed expressions can become part of the ORDER BY clause.
	column := map[string]string{
		"issue_date":    "issue_date",
		"learner_name":  "l.name",
		"course_title":  "s.title",
		"serial_number": "c.serial_number",
	}[c.DefaultQuery("sort", "issue_date")]
	order := c.DefaultQuery("order", "desc")
	if column == "" || (order != "asc" && order != "desc") {
		return f, invalid
	}
	f.order = " ORDER BY " + column + " " + order + ", c.id " + order
	return f, nil
}

const dayColumn = "local_day(c.issued_at,?) AS issue_date"

func (a *App) list(c *gin.Context, who actor) (any, error) {
	f, err := parseFilter(c, who)
	if err != nil {
		return nil, err
	}
	page, size, err := pagination(c)
	if err != nil {
		return nil, err
	}
	ctx := c.Request.Context()
	// Count and page must see the same snapshot even during issuance.
	tx, err := a.read.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var total int
	if err := tx.QueryRowContext(ctx, "SELECT count(*)"+f.from, f.args...).Scan(&total); err != nil {
		return nil, err
	}
	items := []certificate{}
	if (page-1)*size < total {
		args := append([]any{who.Zone}, f.args...)
		args = append(args, size, (page-1)*size)
		rows, err := tx.QueryContext(ctx, "SELECT "+fields+","+dayColumn+f.from+f.order+" LIMIT ? OFFSET ?", args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var x certificate
			var day string
			if err = rows.Scan(&x.ID, &x.Serial, &x.Learner, &x.Course, &x.Issued, &x.Status, &day); err != nil {
				return nil, err
			}
			items = append(items, x)
		}
		if err = rows.Err(); err != nil {
			return nil, err
		}
	}
	return gin.H{"timezone": who.Zone, "items": items, "page": page, "page_size": size, "total": total}, nil
}

func (a *App) export(c *gin.Context, who actor) (any, error) {
	f, err := parseFilter(c, who)
	if err != nil {
		return nil, err
	}
	args := append([]any{who.Zone}, f.args...)
	rows, err := a.read.QueryContext(c.Request.Context(), "SELECT l.name,s.title,c.serial_number,"+dayColumn+f.from+f.order, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// Surface errors from SQLite's initial sort before committing the response headers.
	more := rows.Next()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="certificates.csv"`)
	w := csv.NewWriter(c.Writer)
	if err = w.Write([]string{"learner_name", "course_title", "serial_number", "issue_date"}); err != nil {
		return nil, err
	}
	var row [4]string
	for i := 1; more; i++ {
		if err = rows.Scan(&row[0], &row[1], &row[2], &row[3]); err != nil {
			return nil, err
		}
		if err = w.Write(row[:]); err != nil {
			return nil, err
		}
		if i%512 == 0 {
			w.Flush()
			if err = w.Error(); err != nil {
				return nil, err
			}
			c.Writer.Flush()
		}
		more = rows.Next()
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	w.Flush()
	return nil, w.Error()
}

func pagination(c *gin.Context) (int, int, error) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		return 0, 0, invalid
	}
	size, err := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if err != nil || size < 1 || size > 100 || page-1 > math.MaxInt/size {
		return 0, 0, invalid
	}
	return page, size, nil
}
