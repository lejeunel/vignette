package find

import (
	r "github.com/lejeunel/vignette/entities/role"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        r.Role
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessFindRole(role r.Role) {
	p.GotSuccess = true
	p.Got = role
}
