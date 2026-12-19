package remove

import (
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessDeleteAnnotation(string) {
	p.GotSuccess = true
}
