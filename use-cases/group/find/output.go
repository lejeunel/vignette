package find

import (
	grp "github.com/lejeunel/vignette/entities/group"
)

type OutputPort interface {
	Error(error)
	SuccessFindGroup(grp.Group)
}
