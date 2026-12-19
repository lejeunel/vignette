package find

import (
	ta "github.com/lejeunel/vignette/entities/task"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        ta.Task
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessFindTask(t ta.Task) {
	p.GotSuccess = true
	p.Got = t
}
