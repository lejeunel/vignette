package modify_bbox

import (
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

type AnnotationRepo interface {
	UpdateBoundingBox(a.AnnotationId, a.BoundingBoxUpdatables, *u.UserId, *time.Time) error
	GroupOfAnnotation(a.AnnotationId) (*string, error)
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
