package scroll

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
)

type ImageRepo interface {
	GetAdjacent(
		im.ImageId,
		clc.CollectionName,
		im.FilterStr,
		im.OrderStr,
		im.ScrollingDirection,
	) (*im.AdjacentImages, error)
	ImageExists(imageId im.ImageId) (bool, error)
}
