package response

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/internal/logger"
	"github.com/xing-zr/ginskiff/internal/trace"
	"go.uber.org/zap"
)

// 业务码五位：第 1 位 1 表示系统错误、2 表示业务错误，中间两位是模块，末两位是具体错误。
// 新增码用 MustRegister 登记，重复的码会在启动时 panic。
const (
	CodeOK          = 0
	CodeServerError = 10101
	CodeParamError  = 10103
)

type codeSpec struct {
	httpStatus int
	message    string
}

var codes = map[int]codeSpec{}

// MustRegister 登记业务码，以及它对应的 HTTP 状态码和文案。
func MustRegister(code, httpStatus int, message string) {
	if _, ok := codes[code]; ok {
		panic(fmt.Sprintf("业务码 %d 已登记", code))
	}
	codes[code] = codeSpec{httpStatus: httpStatus, message: message}
}

func init() {
	MustRegister(CodeOK, http.StatusOK, "ok")
	MustRegister(CodeServerError, http.StatusInternalServerError, "服务器内部错误，请稍后再试")
	MustRegister(CodeParamError, http.StatusBadRequest, "参数错误")
}

// Result 统一接口返回。
type Result struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}

// Error 业务错误。HTTP 状态码和业务码分开。
type Error struct {
	HTTPStatus int
	Code       int
	Message    string
	Err        error
}

func NewError(httpStatus, code int, message string) *Error {
	return &Error{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
	}
}

func (e *Error) WithError(err error) *Error {
	e.Err = err
	return e
}

func (e *Error) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Text 返回业务码对应的描述。
func Text(code int) string {
	if spec, ok := codes[code]; ok {
		return spec.message
	}
	return "未知错误"
}

// FromCode 按已登记的业务码构造错误，HTTP 状态码和文案来自登记表。
func FromCode(code int) *Error {
	spec, ok := codes[code]
	if !ok {
		return NewError(http.StatusInternalServerError, code, "未知错误")
	}
	return NewError(spec.httpStatus, code, spec.message)
}

// OK 返回成功结果。
func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Result{
		Code:    CodeOK,
		Message: Text(CodeOK),
		Data:    data,
		TraceID: trace.ID(c.Request.Context()),
	})
}

// Fail 返回失败结果，并中断后续处理。
func Fail(c *gin.Context, httpStatus, code int, message string) {
	c.AbortWithStatusJSON(httpStatus, Result{
		Code:    code,
		Message: message,
		TraceID: trace.ID(c.Request.Context()),
	})
}

// Abort 记录业务错误里携带的原因，并把业务码返回给调用方。
func Abort(c *gin.Context, err *Error) {
	if err.Err != nil {
		logger.Logger.Error(err.Message,
			zap.String("trace_id", trace.ID(c.Request.Context())),
			zap.Int("code", err.Code),
			zap.Error(err.Err),
		)
	}
	Fail(c, err.HTTPStatus, err.Code, err.Message)
}
