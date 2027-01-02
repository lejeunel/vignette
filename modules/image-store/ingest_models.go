package image_store

import (
	"io"

	an "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	u "github.com/lejeunel/vignette/entities/user"
)

type IngestRequest struct {
	UserId        u.UserId
	Collection    string
	Labels        []string
	BoundingBoxes []b.BoundingBoxRequest
	Polygons      []an.PolygonRequest
	Meta          []m.MetaData
	Reader        io.Reader
}

type IngestResponse struct {
	ImageId    im.ImageId
	Collection string
}
