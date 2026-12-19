package update

import (
	rl "github.com/lejeunel/vignette/entities/role"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        rl.Role
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessUpdateRole(r rl.Role) {
	p.GotSuccess = true
	p.Got = r
}

type FailingAuth struct{}
