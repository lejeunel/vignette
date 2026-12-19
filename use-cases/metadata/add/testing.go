package add

import (
	im "github.com/lejeunel/vignette/entities/image"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	GotSuccess bool
	Got        *im.Image
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessAddMetadata(image im.Image) {
	p.GotSuccess = true
	p.Got = &image
}
