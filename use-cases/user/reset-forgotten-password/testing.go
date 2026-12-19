package reset_forgotten_password

import (
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessResetForgottenPassword() {
	p.GotSuccess = true
}
