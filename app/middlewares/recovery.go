package middlewares

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
	"github.com/xing-zr/ginskiff/internal/logger"
	"github.com/xing-zr/ginskiff/internal/trace"
	"go.uber.org/zap"
	"net"
	"net/http/httputil"
	"os"
	"strings"
	"time"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 获取用户的请求信息
				httpRequest, _ := httputil.DumpRequest(c.Request, true)

				// 链接中断，客户端中断连接为正常行为，不需要记录堆栈信息
				var brokenPipe bool
				if ne, ok := err.(*net.OpError); ok {
					if se, ok := ne.Err.(*os.SyscallError); ok {
						errStr := strings.ToLower(se.Error())
						if strings.Contains(errStr, "broken pipe") || strings.Contains(errStr, "connection reset by peer") {
							brokenPipe = true
						}
					}
				}
				// 链接中断的情况
				if brokenPipe {
					logger.Logger.WithOptions(zap.AddCallerSkip(-1)).Error(c.Request.URL.Path,
						zap.String("trace_id", trace.ID(c.Request.Context())),
						zap.Time("time", time.Now()),
						zap.Any("error", err),
						zap.String("request", string(httpRequest)),
					)
					c.Error(err.(error))
					c.Abort()
					// 链接已断开，无法写状态码
					return
				}

				// 如果不是链接中断，就开始记录堆栈信息
				logger.Logger.WithOptions(zap.AddCallerSkip(-1)).Error("recovery from panic",
					zap.String("trace_id", trace.ID(c.Request.Context())),
					zap.Time("time", time.Now()),               // 记录时间
					zap.Any("error", err),                      // 记录错误信息
					zap.String("request", string(httpRequest)), // 请求信息
					zap.Stack("stacktrace"),                    // 调用堆栈信息
				)

				serverErr := response.FromCode(response.CodeServerError)
				response.Fail(c, serverErr.HTTPStatus, serverErr.Code, serverErr.Message)
			}
		}()

		c.Next()
	}
}
