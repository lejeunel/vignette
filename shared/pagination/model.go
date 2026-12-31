package pagination

import (
	"fmt"

	e "github.com/lejeunel/vignette/shared/errors"
)

type Pagination struct {
	TotalRecords int64
	Page         int64
	PageSize     int
	TotalPages   int64
}

// New builds the pagination info of a returned page. TotalPages is derived
// from the requested pageSize, while PageSize is the number of items actually
// available on that page (e.g. requesting 10 items when only 2 exist yields 2).
func New(page int64, pageSize int, totalRecords int64) Pagination {
	offset := (page - 1) * int64(pageSize)
	available := max(min(int64(pageSize), totalRecords-offset), 0)
	return Pagination{
		TotalRecords: totalRecords,
		Page:         page,
		PageSize:     int(available),
		TotalPages:   (totalRecords + int64(pageSize) - 1) / int64(pageSize),
	}
}

func Validate(page int64, pageSize int) error {
	if page < 1 {
		return fmt.Errorf(
			"validating page number: found non-positive value (%v): %w",
			page,
			e.ErrValidation,
		)
	}
	if pageSize < 1 {
		return fmt.Errorf(
			"validating page size: found pageSize < 1, value (%v): %w",
			pageSize,
			e.ErrValidation,
		)
	}
	return nil
}

type PaginationParams struct {
	PageSize int
	Page     int64
}

func NewPaginationParamsFromOptional(
	pageSize *int,
	page *int64,
	defaultPageSize int,
) PaginationParams {
	r := PaginationParams{Page: 1, PageSize: defaultPageSize}
	if pageSize != nil {
		r.PageSize = *pageSize
	}
	if page != nil {
		r.Page = *page
	}
	return r
}

func (p *PaginationParams) Sanitize(defaultPageSize int, maxPageSize int) {
	if p.PageSize <= 0 {
		p.PageSize = defaultPageSize
	}
	if p.PageSize > maxPageSize {
		p.PageSize = maxPageSize
	}
	if p.Page <= 0 {
		p.Page = 1
	}
}
