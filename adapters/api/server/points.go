package server

import (
	"fmt"

	"github.com/lejeunel/vignette/adapters/api/models"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
)

// pointsFromModel converts API points into domain points. Each point must
// hold exactly two coordinates (x, y): the generated models do not enforce
// the spec's minItems/maxItems, so a malformed point would otherwise cause
// an out-of-range index.
func pointsFromModel(points []models.Point) (p.Points, error) {
	var res p.Points
	for i, point := range points {
		if len(point) != 2 {
			return p.Points{}, fmt.Errorf(
				"point %v must have exactly 2 coordinates, got %v", i, len(point))
		}
		res.Append(point[0], point[1])
	}
	return res, nil
}
