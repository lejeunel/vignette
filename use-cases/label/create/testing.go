package create

import (
	l "github.com/lejeunel/vignette/entities/label"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        l.Label
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessCreateLabel(r l.Label) {
	p.GotSuccess = true
	p.Got = r
}
