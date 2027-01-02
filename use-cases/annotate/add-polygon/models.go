package add_polygon

import (
	an "github.com/lejeunel/vignette/entities/annotation"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
)

type Response struct {
	Id an.AnnotationId
}

type Request struct {
	ImageId    string
	Collection string
	Label      string
	Points     p.Points
}
