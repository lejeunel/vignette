package assign_label

import (
	"time"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

type AnnotationRepo interface {
	AddImageLabel(im.ImageId, clc.CollectionName, an.ImageLabel, *u.UserId, *time.Time) error
	FindImageLabels(im.ImageId, clc.CollectionName) ([]an.ImageLabel, error)
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}
