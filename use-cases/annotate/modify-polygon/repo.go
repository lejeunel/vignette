package modify_polygon

import (
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

type AnnotationRepo interface {
	UpdatePolygon(a.AnnotationId, p.PolygonUpdatables, *u.UserId, *time.Time) error
	GroupOfAnnotation(a.AnnotationId) (*string, error)
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
