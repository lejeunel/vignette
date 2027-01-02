package modify_polygon

import (
	a "github.com/lejeunel/vignette/entities/annotation"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
)

type Response struct {
	Id a.AnnotationId
}

type Request struct {
	AnnotationId string
	Label        string
	Points       p.Points
}
