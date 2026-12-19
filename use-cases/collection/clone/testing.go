package clone

import (
	fk "github.com/lejeunel/vignette/fakes"
	testing "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        Response
	GotSuccess bool
	testing.TestingErrPresenter
}

func (p *FakePresenter) SuccessSubmitCloneTask(r Response) {
	p.Got = r
	p.GotSuccess = true
}

func Setup() (Interactor, FakePresenter) {
	itr := New(
		&fk.ImageStore{},
		&fk.ImageRepo{},
		&fk.CollectionRepo{},
		&fk.GroupRepo{},
		&fk.EventLogger{}, fk.NewLogger(), &fk.JobQueue{})
	p := FakePresenter{}
	return itr, p
}
