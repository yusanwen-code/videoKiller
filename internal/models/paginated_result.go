// 文件: paginated_result.go
// 职责: 定义PaginatedResult泛型实体

package models

// PaginatedResult 分页结果
type PaginatedResult struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}
