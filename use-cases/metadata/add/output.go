package add

import (
	im "github.com/lejeunel/vignette/entities/image"
)

type OutputPort interface {
	Error(error)
	SuccessAddMetadata(im.Image)
}
