package list

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type Repo interface {
	List(pa.PaginationParams) (*[]clc.Collection, error)
	Count() (*int64, error)
}
