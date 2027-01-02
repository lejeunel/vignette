package add_polygon

import (
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Repo interface {
	AddPolygon(im.ImageId, clc.CollectionName, p.Polygon) error
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
