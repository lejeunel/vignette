package delete

import (
	u "github.com/lejeunel/vignette/entities/user"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessDeleteUser(u.UserId) {
	p.GotSuccess = true
}
