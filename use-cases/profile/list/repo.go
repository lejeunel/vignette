package list

import (
	pr "github.com/lejeunel/vignette/entities/profile"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type Repo interface {
	List(pag.PaginationParams) ([]pr.Profile, error)
	Count() (*int64, error)
}
