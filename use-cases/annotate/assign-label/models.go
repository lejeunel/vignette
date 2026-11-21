package assign_label

import (
	an "github.com/lejeunel/go-image-annotator/entities/annotation"
)

type Response struct {
	Id         an.AnnotationId
	ImageId    string
	Collection string
	Label      string
}

type Request struct {
	ImageId    string
	Collection string
	Label      string
}
