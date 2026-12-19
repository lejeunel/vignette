package find

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        clc.Collection
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessFindCollection(c clc.Collection) {
	p.GotSuccess = true
	p.Got = c
}
