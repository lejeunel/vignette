package image_store

import (
	"io"

	b "github.com/lejeunel/vignette/entities/annotation/box"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	u "github.com/lejeunel/vignette/entities/user"
)

type IngestRequest struct {
	UserId        u.UserId
	Collection    string
	Labels        []string
	BoundingBoxes []b.BoundingBoxRequest
	Polygons      []p.PolygonRequest
	Meta          []m.MetaData
	Reader        io.Reader
}

type IngestResponse struct {
	ImageId    im.ImageId
	Collection string
}
