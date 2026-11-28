package middlewares

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/trace"
)

// Cors 跨域处理。正常请求和预检请求都带上允许跨域的响应头。
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X_Requested_With, "+trace.Header)
		c.Header("Access-Control-Expose-Headers", trace.Header)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
