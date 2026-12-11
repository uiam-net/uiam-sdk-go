package rest

// Pagination 是 unilibs PageResult 的分页元数据（wire snake_case）。
// R5 定标：字段名与请求参数同名 page（原 current 已随 unilibs 5.2.x 退役）。
type Pagination struct {
	Total int64 `json:"total"`
	Size  int64 `json:"size"`
	Page  int64 `json:"page"`
	Pages int64 `json:"pages"`
}

// PageResult 是 unilibs `PageResult<T>` 的 wire 形状：`{data, pagination}`。
type PageResult[T any] struct {
	Data       []T         `json:"data"`
	Pagination *Pagination `json:"pagination"`
}
