package image

import (
	"crypto/rand"
	"fmt"
	"io"
	"strings"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	clc "github.com/lejeunel/vignette/entities/collection"
	m "github.com/lejeunel/vignette/entities/meta"
	e "github.com/lejeunel/vignette/shared/errors"
)

type Specs struct {
	MIMEType   string
	Width      int
	Height     int
	IngestedAt time.Time
}

type AdjacentImages struct {
	Prev *BaseImage
	Next *BaseImage
}

type BaseImage struct {
	Id         ImageId
	Collection string
}
type ImageInfo struct {
	Id ImageId
	Specs
	Hash []byte
}

type Image struct {
	Id            ImageId
	Collection    clc.Collection
	Specs         Specs
	Labels        []a.ImageLabel
	BoundingBoxes []b.BoundingBox
	Polygons      []p.Polygon
	Meta          []m.MetaData
	Opener        Opener
	Hash          []byte
}

// Opener lazily yields the raw-data of an image.
type Opener func() (io.ReadCloser, error)

// Open returns a reader on the raw-data of the image.
func (i Image) Open() (io.ReadCloser, error) {
	if i.Opener == nil {
		return nil, fmt.Errorf(
			"opening raw-data of image %v: no source attached: %w",
			i.Id,
			e.ErrInternal,
		)
	}
	return i.Opener()
}

func (i *Image) AddLabel(l a.ImageLabel) error {
	for _, an := range i.Labels {
		if an.Label.Name == l.Label.Name {
			return fmt.Errorf(
				"adding label %v to image: found duplicate: %w",
				l.Label.Name,
				e.ErrValidation,
			)
		}
	}
	i.Labels = append(i.Labels, l)
	return nil
}

func (i *Image) AddBoundingBox(box b.BoundingBox) error {
	if err := b.ValidateBoundingBox(box.Xc, box.Yc, box.Width, box.Height, box.Angle); err != nil {
		return fmt.Errorf("adding bounding box to image: %w", err)
	}
	i.BoundingBoxes = append(i.BoundingBoxes, box)
	return nil
}

func (i *Image) AddMeta(key string, value any) {
	i.Meta = append(i.Meta, m.MetaData{Key: key, Value: value})
}

func (i *Image) AddPolygon(polygon p.Polygon) error {
	if err := p.ValidatePolygon(polygon.Points); err != nil {
		return fmt.Errorf("adding polygon to image: %w", err)
	}
	i.Polygons = append(i.Polygons, polygon)
	return nil
}

func (i *Image) NumAnnotations() int {
	return len(i.Labels) + len(i.BoundingBoxes) + len(i.Polygons)
}

func (i *Image) LabelNames() []string {
	labelNames := []string{}
	for _, label := range i.Labels {
		labelNames = append(labelNames, label.Label.Name)
	}
	return labelNames
}

func (i *Image) BoundingBoxSummary() []b.BoundingBoxResponse {
	summary := []b.BoundingBoxResponse{}
	for _, bbox := range i.BoundingBoxes {
		summary = append(
			summary,
			b.BoundingBoxResponse{
				Label:  bbox.Label.Name,
				Xc:     bbox.Xc,
				Yc:     bbox.Yc,
				Width:  bbox.Width,
				Height: bbox.Height,
			},
		)
	}
	return summary
}

func (i Image) Filename() (*string, error) {
	return MakeImageFileName(i.Id, i.Specs.MIMEType)
}

func NewImage(collection clc.Collection, opts ...Option) Image {
	image := &Image{Id: NewImageId(), Collection: collection}

	for _, opt := range opts {
		opt(image)
	}
	return *image
}

type ImageType int

const (
	JPEG ImageType = iota
	PNG
)

func (t ImageType) String() string {
	return []string{"image/jpeg", "image/png"}[t]
}

type Option func(*Image)

func WithType(t ImageType) Option {
	return func(i *Image) {
		i.Specs.MIMEType = t.String()
	}
}

func WithId(id ImageId) Option {
	return func(i *Image) {
		i.Id = id
	}
}

func WithIngestionTime(t time.Time) Option {
	return func(i *Image) {
		i.Specs.IngestedAt = t
	}
}

func WithHash(h []byte) Option {
	return func(i *Image) {
		i.Hash = h
	}
}

// WithRandomHash sets a random 32-byte hash (the size of a SHA-256 digest).
func WithRandomHash() Option {
	return func(i *Image) {
		i.Hash = make([]byte, 32)
		rand.Read(i.Hash)
	}
}

func MakeImageFileName(id ImageId, mimetype string) (*string, error) {
	mimeTypeParts := strings.Split(mimetype, "/")
	if len(mimeTypeParts) != 2 {
		return nil, fmt.Errorf(
			"inferring filename given MIME type %v: %w",
			mimetype,
			e.ErrValidation,
		)
	}
	filename := fmt.Sprintf("%v.%v", id.String(), mimeTypeParts[1])
	return &filename, nil
}

type ScrollingDirection int

const (
	ScrollNext ScrollingDirection = iota
	ScrollPrevious
)
