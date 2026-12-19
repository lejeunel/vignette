package slice

import (
	im "github.com/lejeunel/vignette/entities/image"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type Repo interface {
	Slice(im.FilterStr, pa.PaginationParams, im.OrderStr) ([]im.BaseImage, error)
	Count(im.FilterStr) (*int64, error)
}
