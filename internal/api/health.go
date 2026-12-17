package api

import (
	"net/http"
	"sync/atomic"

	"github.com/gin-gonic/gin"

	"requestmocking/internal/version"
)

// draining 在收到 SIGTERM 后置位：进程继续响应已建立连接，但 /readyz 返回 503，
// 供编排系统在排空窗口内摘除流量。
var draining atomic.Bool

// SetDraining 标记进程进入排空状态。
func SetDraining() { draining.Store(true) }

func livez(c *gin.Context) {
	c.String(http.StatusOK, "ok")
}

func readyz(c *gin.Context) {
	if draining.Load() {
		c.String(http.StatusServiceUnavailable, "draining")
		return
	}
	c.String(http.StatusOK, "ready")
}

func versionInfo(c *gin.Context) {
	c.JSON(http.StatusOK, version.Info())
}
