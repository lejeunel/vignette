package copy

import (
	im "github.com/lejeunel/vignette/entities/image"
)

type Request struct {
	ImageId     string
	Source      string
	Destination string
	Deep        bool
}

type Response struct {
	Image im.Image
}
