package find

import (
	"fmt"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
)

type Interface interface {
	Execute(Request, OutputPort)
}
type ImageStore interface {
	Find(im.ImageId, clc.CollectionName) (*im.Image, error)
}

type Interactor struct {
	ImageStore
}

func New(store ImageStore) Interactor {
	return Interactor{ImageStore: store}
}

func (i Interactor) Execute(r Request, out OutputPort) {
	errCtx := "reading image meta-data"
	imageId, err := im.NewImageIdFromString(r.ImageId)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	image, err := i.ImageStore.Find(imageId, r.Collection)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	out.SuccessReadImage(*image)
}
