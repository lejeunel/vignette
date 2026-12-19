package list

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	"github.com/lejeunel/vignette/shared/pagination"
)

type Response struct {
	Collections []clc.Collection
	Pagination  pagination.Pagination
}
