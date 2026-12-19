package create

import (
	pr "github.com/lejeunel/vignette/entities/profile"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        pr.Profile
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessCreateProfile(profile pr.Profile) {
	p.GotSuccess = true
	p.Got = profile
}
