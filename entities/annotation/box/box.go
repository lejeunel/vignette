package box

import (
	"fmt"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	e "github.com/lejeunel/vignette/shared/errors"
)

type BoundingBox struct {
	Id     a.AnnotationId
	Label  lbl.Label
	Xc     float32
	Yc     float32
	Width  float32
	Height float32
	Angle  float32
	Author *u.UserId
	Time   *time.Time
}

type BoundingBoxResponse struct {
	Label  string
	Xc     float32
	Yc     float32
	Width  float32
	Height float32
}

type BoundingBoxRequest struct {
	Label  string
	Xc     float32
	Yc     float32
	Width  float32
	Height float32
}

type BoundingBoxUpdatables struct {
	Label  lbl.Label
	Xc     float32
	Yc     float32
	Width  float32
	Height float32
	Angle  float32
}

type Option func(*BoundingBox)

func WithAngle(ang float32) Option {
	return func(c *BoundingBox) {
		c.Angle = ang
	}
}

func WithId(id a.AnnotationId) Option {
	return func(c *BoundingBox) {
		c.Id = id
	}
}

func (b *BoundingBox) SetAuthor(a u.UserId) *BoundingBox {
	b.Author = &a
	return b
}

func (b *BoundingBox) SetTime(t time.Time) *BoundingBox {
	b.Time = &t
	return b
}

func NewBoundingBox(xc float32, yc float32,
	width float32, height float32, label lbl.Label, opts ...Option,
) BoundingBox {
	b := &BoundingBox{
		Id:     a.NewAnnotationId(),
		Xc:     xc,
		Yc:     yc,
		Width:  width,
		Height: height,
		Label:  label,
	}
	for _, opt := range opts {
		opt(b)
	}
	return *b
}

func ValidateBoundingBox(
	xc float32,
	yc float32,
	width float32,
	height float32,
	angle float32,
) error {
	errCtx := "validating bounding box"
	if width <= 0 {
		return fmt.Errorf(
			"%v: checking whether width (%v) <= 0: %w",
			errCtx,
			width,
			e.ErrValidation,
		)
	}
	return nil
}
