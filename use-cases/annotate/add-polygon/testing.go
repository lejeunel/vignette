package add_polygon

import (
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        Response
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessAddPolygon(r Response) {
	p.Got = r
	p.GotSuccess = true
}
