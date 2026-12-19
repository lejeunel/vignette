package list

import (
	u "github.com/lejeunel/vignette/entities/user"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type Store interface {
	List(pag.PaginationParams) ([]u.User, *pag.Pagination, error)
}
