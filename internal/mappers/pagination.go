package mappers

import (
	"math"

	"github.com/dhanush0x96c/desafio/internal/api"
)

const DefaultPageSize = 20
const MaxPageSize = 100

// Pagination normalises page/page_size query params and returns
// the SQL limit, offset, and the normalised values.
func Pagination(page, pageSize *int) (limit int32, offset int32, normPage int, normSize int) {
	normPage = 1
	normSize = DefaultPageSize

	if page != nil && *page > 0 {
		normPage = *page
	}
	if pageSize != nil && *pageSize > 0 {
		normSize = *pageSize
	}
	if normSize > MaxPageSize {
		normSize = MaxPageSize
	}

	limit = int32(normSize)
	offset = int32((normPage - 1) * normSize)
	return
}

// PageMeta builds an api.PaginationMeta from the total count and normalised params.
func PageMeta(total int64, page, pageSize int) api.PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(pageSize)))
	}
	return api.PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		Total:      int(total),
		TotalPages: totalPages,
	}
}
