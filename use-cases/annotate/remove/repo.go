package remove

import (
	a "github.com/lejeunel/vignette/entities/annotation"
)

type Repo interface {
	RemoveAnnotation(a.AnnotationId) error
	GroupOfAnnotation(a.AnnotationId) (*string, error)
	Exists(a.AnnotationId) (*bool, error)
}
