package slice

import (
	im "github.com/lejeunel/vignette/entities/image"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type Request struct {
	im.FilterStr
	pa.PaginationParams
	im.OrderStr
}

type Response struct {
	Images     []im.Image
	Pagination pa.Pagination
	im.FilterStr
	im.OrderStr
}
