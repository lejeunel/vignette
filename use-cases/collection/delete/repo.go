package delete

import (
	"iter"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
)

type ImageRepo interface {
	Iterate(im.FilterStr, int) iter.Seq2[im.BaseImage, error]
}

type CollectionRepo interface {
	Find(string) (*clc.Collection, error)
	Delete(string) error
}
