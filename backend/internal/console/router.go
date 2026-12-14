package console

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type problem struct {
	status        int
	code, message string
}

func (e *problem) Error() string { return e.code }

var (
	invalid      = &problem{400, "INVALID_REQUEST", "请求参数无效"}
	unauthorized = &problem{401, "INVALID_ACTOR", "请指定有效的管理员"}
	missing      = &problem{404, "NOT_FOUND", "资源不存在"}
	conflict     = &problem{409, "IDEMPOTENCY_CONFLICT", "该键已用于不同请求"}
	busy         = &problem{503, "DATABASE_BUSY", "数据库繁忙，请稍后重试"}
	internal     = &problem{500, "INTERNAL_ERROR", "服务内部错误"}
)

func fail(c *gin.Context, err error) {
	var p *problem
	var se *sqlite.Error
	switch {
	case errors.As(err, &p):
	case errors.Is(err, sql.ErrNoRows):
		p = missing
	case errors.As(err, &se) && (se.Code()&255 == sqlite3.SQLITE_BUSY || se.Code()&255 == sqlite3.SQLITE_LOCKED):
		p = busy
	default:
		log.Printf("%s %s: %v", c.Request.Method, c.FullPath(), err)
		p = internal
	}
	if c.Writer.Written() {
		// A partially sent CSV cannot be replaced with a JSON error.
		panic(http.ErrAbortHandler)
	}
	c.AbortWithStatusJSON(p.status, gin.H{"error": gin.H{"code": p.code, "message": p.message}})
}

type actor struct {
	ID, Tenant int64
	Zone       string
}

type endpoint func(*gin.Context, actor) (any, error)

func (a *App) scoped(fn endpoint) gin.HandlerFunc {
	return func(c *gin.Context) {
		var who actor
		headers := c.Request.Header.Values("X-Actor")
		if len(headers) != 1 || headers[0] == "" {
			fail(c, unauthorized)
			return
		}
		err := a.read.QueryRowContext(c.Request.Context(), `SELECT a.id,t.id,t.timezone
            FROM admins a JOIN tenants t ON t.id=a.tenant_id WHERE a.email=?`, headers[0]).Scan(&who.ID, &who.Tenant, &who.Zone)
		if errors.Is(err, sql.ErrNoRows) {
			err = unauthorized
		}
		if err != nil {
			fail(c, err)
			return
		}
		c.Header("Cache-Control", "no-store")
		data, err := fn(c, who)
		if err != nil {
			fail(c, err)
			return
		}
		if data != nil {
			c.JSON(http.StatusOK, data)
		}
	}
}

func (a *App) Router() *gin.Engine {
	r := gin.New()
	r.SetTrustedProxies(nil)
	r.Use(gin.CustomRecovery(func(c *gin.Context, v any) {
		if v == http.ErrAbortHandler || c.Writer.Written() {
			panic(http.ErrAbortHandler)
		}
		fail(c, internal)
	}))
	api := r.Group("/api/v1")
	api.GET("/actors", a.actors)
	api.GET("/courses", a.scoped(a.courses))
	api.GET("/learners", a.scoped(a.learners))
	api.GET("/learners/:id/enrollments", a.scoped(a.enrollments))
	api.GET("/audit-logs", a.scoped(a.auditLogs))
	certs := api.Group("/certificates")
	certs.GET("", a.scoped(a.list))
	certs.GET("/export", a.scoped(a.export))
	certs.GET("/:id", a.scoped(a.detail))
	certs.POST("/bulk-issue", a.scoped(a.bulkIssue))
	certs.POST("/:id/revoke", a.scoped(a.revoke))
	r.NoRoute(func(c *gin.Context) { fail(c, missing) })
	return r
}

func pathID(c *gin.Context) (int64, error) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, invalid
	}
	return id, nil
}
