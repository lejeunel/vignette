package create

import (
	lbl "github.com/lejeunel/vignette/entities/label"
)

type OutputPort interface {
	SuccessCreateLabel(lbl.Label)
	Error(error)
}
