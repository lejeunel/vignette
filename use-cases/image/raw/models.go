package raw

import (
	"io"

	im "github.com/lejeunel/vignette/entities/image"
)

type Request struct {
	ImageId string
}

type Response struct {
	io.ReadCloser
	im.Specs
}
