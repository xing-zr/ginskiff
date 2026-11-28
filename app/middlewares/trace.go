package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/trace"
)

// Trace 为每个请求分配 ID，并写回响应头。调用方传入的 X-Request-Id 会沿用。
func Trace() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(trace.Header)
		if id == "" {
			id = trace.NewID()
		}
		c.Request = c.Request.WithContext(trace.WithID(c.Request.Context(), id))
		c.Header(trace.Header, id)
		c.Next()
	}
}
