package find

import (
	lbl "github.com/lejeunel/vignette/entities/label"
)

type OutputPort interface {
	SuccessFindLabel(lbl.Label)
	Error(error)
}
