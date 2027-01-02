package add_bbox

import (
	b "github.com/lejeunel/vignette/entities/annotation/box"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Repo interface {
	AddBoundingBox(im.ImageId, clc.CollectionName, b.BoundingBox) error
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
