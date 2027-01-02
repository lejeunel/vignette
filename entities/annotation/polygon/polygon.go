package polygon

import (
	"fmt"
	"math"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	e "github.com/lejeunel/vignette/shared/errors"
)

type Points struct {
	Coordinates [][2]float32
}

func (p *Points) Append(x, y float32) {
	p.Coordinates = append(p.Coordinates, [2]float32{x, y})
}

func (p Points) MaxX() float32 {
	if len(p.Coordinates) == 0 {
		return float32(math.Inf(1))
	}

	r := float32(math.Inf(-1))
	for _, p := range p.Coordinates {
		if p[0] > r {
			r = p[0]
		}
	}
	return r
}

func (p Points) MaxY() float32 {
	if len(p.Coordinates) == 0 {
		return float32(math.Inf(1))
	}

	r := float32(math.Inf(-1))
	for _, p := range p.Coordinates {
		if p[1] > r {
			r = p[1]
		}
	}
	return r
}

func (p Points) MinX() float32 {
	if len(p.Coordinates) == 0 {
		return float32(math.Inf(-1))
	}

	r := float32(math.Inf(1))
	for _, p := range p.Coordinates {
		if p[0] < r {
			r = p[0]
		}
	}
	return r
}

func (p Points) MinY() float32 {
	if len(p.Coordinates) == 0 {
		return float32(math.Inf(-1))
	}

	r := float32(math.Inf(1))
	for _, p := range p.Coordinates {
		if p[1] < r {
			r = p[1]
		}
	}
	return r
}

type Polygon struct {
	Id     a.AnnotationId
	Label  lbl.Label
	Points Points
	Author *u.UserId
	Time   *time.Time
}

type PolygonRequest struct {
	Label  string
	Points Points
}

type PolygonUpdatables struct {
	Label  lbl.Label
	Points Points
}

// minPolygonArea is the smallest area, in squared pixels, that a polygon
// may enclose. Comparing with a tolerance rather than with zero absorbs
// floating-point rounding: collinear points with non-integer coordinates
// can yield a tiny, non-zero area.
const minPolygonArea = 1e-6

// ValidatePolygon checks that points describe a usable polygon: at least
// three points, finite coordinates, and a non-zero enclosed area (see
// Points.Area).
func ValidatePolygon(points Points) error {
	errCtx := "validating polygon"
	n := len(points.Coordinates)
	if n < 3 {
		return fmt.Errorf(
			"%v: checking whether number of points (%v) < 3: %w",
			errCtx,
			n,
			e.ErrValidation,
		)
	}
	for i, p := range points.Coordinates {
		for _, c := range p {
			if math.IsNaN(float64(c)) || math.IsInf(float64(c), 0) {
				return fmt.Errorf(
					"%v: checking whether point %v (%v) has finite coordinates: %w",
					errCtx,
					i,
					p,
					e.ErrValidation,
				)
			}
		}
	}
	if area := points.Area(); area < minPolygonArea {
		return fmt.Errorf(
			"%v: checking whether area (%v) is zero: points are collinear or repeated: %w",
			errCtx,
			area,
			e.ErrValidation,
		)
	}
	return nil
}

// Area returns the area enclosed by the polygon whose vertices are the
// points, taken in order, using the shoelace formula (also called Gauss's
// area formula)
func (p Points) Area() float64 {
	n := len(p.Coordinates)
	var sum float64
	for i := range n {
		cur, next := p.Coordinates[i], p.Coordinates[(i+1)%n]
		sum += float64(cur[0])*float64(next[1]) - float64(next[0])*float64(cur[1])
	}
	return math.Abs(sum) / 2
}

func (p *Polygon) SetAuthor(a u.UserId) *Polygon {
	p.Author = &a
	return p
}

func (p *Polygon) SetTime(t time.Time) *Polygon {
	p.Time = &t
	return p
}

type Option func(*Polygon)

func WithId(id a.AnnotationId) Option {
	return func(p *Polygon) {
		p.Id = id
	}
}

func NewPolygon(points Points, label lbl.Label, opts ...Option) Polygon {
	p := &Polygon{Id: a.NewAnnotationId(), Points: points, Label: label}
	for _, opt := range opts {
		opt(p)
	}
	return *p
}
