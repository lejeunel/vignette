package update

import (
	c "github.com/lejeunel/vignette/entities/collection"
)

type OutputPort interface {
	SuccessUpdateCollection(c.Collection)
	Error(error)
}
