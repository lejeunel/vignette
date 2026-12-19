package create

import (
	c "github.com/lejeunel/vignette/entities/collection"
)

type OutputPort interface {
	SuccessCreateCollection(c.Collection)
	Error(error)
}
