package find

import (
	grp "github.com/lejeunel/vignette/entities/group"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        grp.Group
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessFindGroup(g grp.Group) {
	p.GotSuccess = true
	p.Got = g
}
