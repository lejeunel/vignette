package ingester

import (
	"io"

	an "github.com/lejeunel/vignette/entities/annotation"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	u "github.com/lejeunel/vignette/entities/user"
)

type Request struct {
	UserId        u.UserId
	Collection    string
	Labels        []string
	BoundingBoxes []an.BoundingBoxRequest
	Polygons      []an.PolygonRequest
	Meta          []m.MetaData
	Reader        io.Reader
}

type Response struct {
	ImageId    im.ImageId
	Collection string
}
