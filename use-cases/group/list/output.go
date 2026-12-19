package list

import (
	g "github.com/lejeunel/vignette/entities/group"
)

type OutputPort interface {
	SuccessListGroups([]g.Group)
	Error(error)
}
