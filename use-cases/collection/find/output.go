package find

import (
	clc "github.com/lejeunel/vignette/entities/collection"
)

type OutputPort interface {
	Error(error)
	SuccessFindCollection(clc.Collection)
}
