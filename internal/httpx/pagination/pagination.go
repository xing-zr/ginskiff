package pagination

import "gorm.io/gorm"

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
)

// Query 列表请求里的分页参数。
type Query struct {
	Page     int `form:"page" json:"page"`
	PageSize int `form:"page_size" json:"page_size"`
}

// PageAndSize 补上缺省页码和每页条数，并限制最大条数。
func (q Query) PageAndSize() (page, pageSize int) {
	page = q.Page
	if page <= 0 {
		page = 1
	}
	pageSize = q.PageSize
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	if pageSize > MaxPageSize {
		pageSize = MaxPageSize
	}
	return page, pageSize
}

// Meta 分页信息。
type Meta struct {
	Total        int64 `json:"total"`
	CurrentPage  int   `json:"current_page"`
	PerPageCount int   `json:"per_page_count"`
}

// Result 列表接口的统一返回。
type Result[T any] struct {
	List       []T  `json:"list"`
	Pagination Meta `json:"pagination"`
}

// New 组装列表和分页信息。list 为空时返回空数组。
func New[T any](list []T, total int64, page, pageSize int) Result[T] {
	if list == nil {
		list = []T{}
	}
	return Result[T]{
		List: list,
		Pagination: Meta{
			Total:        total,
			CurrentPage:  page,
			PerPageCount: pageSize,
		},
	}
}

// Scope 给 GORM 查询加上偏移和条数。
func Scope(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset((page - 1) * pageSize).Limit(pageSize)
	}
}
