package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/models"
	"github.com/xing-zr/ginskiff/internal/db"
	"github.com/xing-zr/ginskiff/internal/httpx/pagination"
	"github.com/xing-zr/ginskiff/internal/httpx/response"
)

// Example 框架用法示例。
type Example struct{}

func NewExample() *Example {
	return &Example{}
}

// Hello 成功返回。GET /api/examples/hello
func (e *Example) Hello(c *gin.Context) {
	response.OK(c, map[string]any{
		"message": "hello",
	})
}

type echoQuery struct {
	Name string `form:"name" binding:"required"`
}

// Echo 读取查询参数。缺少 name 时返回参数错误。GET /api/examples/echo?name=skiff
func (e *Example) Echo(c *gin.Context) {
	var query echoQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Abort(c, response.NewError(http.StatusBadRequest, response.CodeParamError, response.Text(response.CodeParamError)).WithError(err))
		return
	}
	response.OK(c, map[string]any{
		"name": query.Name,
	})
}

// Users 分页查询用户。GET /api/examples/users?page=1&page_size=10
func (e *Example) Users(c *gin.Context) {
	var query pagination.Query
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Abort(c, response.NewError(http.StatusBadRequest, response.CodeParamError, response.Text(response.CodeParamError)).WithError(err))
		return
	}
	page, pageSize := query.PageAndSize()

	var total int64
	if err := db.With(c).Model(&models.Users{}).Count(&total).Error; err != nil {
		response.Abort(c, response.NewError(http.StatusInternalServerError, response.CodeServerError, response.Text(response.CodeServerError)).WithError(err))
		return
	}

	var list []models.Users
	if err := db.With(c).Scopes(pagination.Scope(page, pageSize)).Find(&list).Error; err != nil {
		response.Abort(c, response.NewError(http.StatusInternalServerError, response.CodeServerError, response.Text(response.CodeServerError)).WithError(err))
		return
	}
	response.OK(c, pagination.New(list, total, page, pageSize))
}
