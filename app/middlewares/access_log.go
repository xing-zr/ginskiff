package middlewares

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/logger"
	"github.com/xing-zr/ginskiff/internal/trace"
	"go.uber.org/zap"
)

// AccessLog 用 Zap 记录访问日志，带上请求 ID。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		logger.Logger.WithOptions(zap.AddCallerSkip(-1)).Info("access",
			zap.String("trace_id", trace.ID(c.Request.Context())),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("route", c.FullPath()),
			zap.String("query", c.Request.URL.RawQuery),
			zap.Int("status", c.Writer.Status()),
			zap.Float64("latency_ms", float64(time.Since(start).Microseconds())/1000),
			zap.String("ip", c.ClientIP()),
		)
	}
}
