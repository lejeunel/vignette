package import_image

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
)

type ImageRepo interface {
	ImageExists(im.ImageId) (bool, error)
	ImageExistsInCollection(im.ImageId, clc.CollectionName) (bool, error)
	AddToCollection(im.ImageId, clc.CollectionName) error
}

type CollectionRepo interface {
	Find(string) (*clc.Collection, error)
}
