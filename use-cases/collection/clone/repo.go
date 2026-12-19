package clone

import (
	"iter"

	clc "github.com/lejeunel/vignette/entities/collection"
	grp "github.com/lejeunel/vignette/entities/group"
	im "github.com/lejeunel/vignette/entities/image"
)

type ImageRepo interface {
	Iterate(im.FilterStr, int) iter.Seq2[im.BaseImage, error]
	AddToCollection(im.ImageId, clc.CollectionName) error
}
type CollectionRepo interface {
	Create(clc.Collection) error
	Exists(string) (bool, error)
	Find(string) (*clc.Collection, error)
}

type GroupRepo interface {
	Find(string) (*grp.Group, error)
}
