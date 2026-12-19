package list

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type Request struct {
	clc.CollectionName
	pa.PaginationParams
}

type Response struct {
	Images     []im.Image
	Pagination pa.Pagination
}
