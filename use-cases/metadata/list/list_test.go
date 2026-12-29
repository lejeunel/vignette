package list

import (
	"testing"

	m "github.com/lejeunel/vignette/entities/meta"
	e "github.com/lejeunel/vignette/shared/errors"
	mt "github.com/lejeunel/vignette/use-cases/metadata/testing"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Base mt.Testing
	Interactor
}

func Setup() Testing {
	base := mt.Setup()
	itr := New(base.MetaDataRepo)
	return Testing{base, itr}
}

func TestErrorOnListShouldFail(t *testing.T) {
	s := Setup()
	s.Base.MetaDataRepo.ErrOnList = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotInternalErr)
}

func TestList(t *testing.T) {
	s := Setup()
	items := []m.MetaData{
		{Key: "first-key", Value: "hello"},
		{Key: "second-key", Value: 123},
	}
	for _, item := range items {
		s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, item.Key, item.Value)
	}
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, items, p.Got.MetaData)
}
