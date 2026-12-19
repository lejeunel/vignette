package list

import (
	l "github.com/lejeunel/vignette/entities/label"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type Repo interface {
	List(pag.PaginationParams) (*[]l.Label, error)
	Count() (int64, error)
}
