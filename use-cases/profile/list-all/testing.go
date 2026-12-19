package list

import (
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        []string
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessListAllProfiles(r []string) {
	p.GotSuccess = true
	p.Got = r
}
