package find

import (
	im "github.com/lejeunel/vignette/entities/image"
)

type OutputPort interface {
	SuccessReadImage(im.Image)
	Error(error)
}
