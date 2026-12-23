package add_polygon

import (
	a "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Repo interface {
	AddPolygon(im.ImageId, clc.CollectionName, a.Polygon) error
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
