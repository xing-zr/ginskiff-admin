package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/db"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
	"github.com/xing-zr/ginskiff/internal/redis"
)

type Health struct{}

func NewHealth() *Health {
	return &Health{}
}

// Healthz 存活探针：进程可响应即可。
func (h *Health) Healthz(c *gin.Context) {
	response.OK(c, gin.H{"status": "ok"})
}

// Readyz 就绪探针：检查数据库与 Redis。
func (h *Health) Readyz(c *gin.Context) {
	checks := gin.H{}

	sqlDB, err := db.DB.DB()
	if err != nil {
		checks["database"] = err.Error()
		notReady(c, checks)
		return
	}
	if err := sqlDB.Ping(); err != nil {
		checks["database"] = err.Error()
		notReady(c, checks)
		return
	}
	checks["database"] = "ok"

	if err := redis.Redis.Ping(c.Request.Context()).Err(); err != nil {
		checks["redis"] = err.Error()
		notReady(c, checks)
		return
	}
	checks["redis"] = "ok"

	response.OK(c, gin.H{"status": "ready", "checks": checks})
}

func notReady(c *gin.Context, checks gin.H) {
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, response.Result{
		Code:    response.CodeServerError,
		Message: "not ready",
		Data:    checks,
	})
}
