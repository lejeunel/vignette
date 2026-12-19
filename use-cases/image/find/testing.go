package find

import (
	im "github.com/lejeunel/vignette/entities/image"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        im.Image
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessReadImage(r im.Image) {
	p.GotSuccess = true
	p.Got = r
}
