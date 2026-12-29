package delete

import (
	"testing"

	fk "github.com/lejeunel/vignette/fakes"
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
	itr := New(base.CollectionRepo, base.MetaDataRepo)
	return Testing{base, itr}
}

func TestHandleAuthError(t *testing.T) {
	s := Setup()
	s.Interactor.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnKeyExistsShouldFail(t *testing.T) {
	s := Setup()
	s.Base.MetaDataRepo.ErrOnKeyExists = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId:    s.Base.Image.Id.String(),
			Collection: s.Base.Collection.Name, Key: "the-key",
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
	assert.False(t, p.GotSuccess)
}

func TestFailOnNonExistingKey(t *testing.T) {
	s := Setup()
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId:    s.Base.Image.Id.String(),
			Collection: s.Base.Collection.Name, Key: "the-key",
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnDelete(t *testing.T) {
	s := Setup()
	key := "the-key"
	value := "the-value"
	s.Base.MetaDataRepo.ErrOnDelete = e.ErrInternal
	s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, key, value)
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name, Key: key},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
	assert.False(t, p.GotSuccess)
}

func TestDelete(t *testing.T) {
	s := Setup()
	key := "the-key"
	value := "the-value"
	s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, key, value)
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId:    s.Base.Image.Id.String(),
			Collection: s.Base.Collection.Name, Key: key,
		},
		p)
	assert.True(t, p.GotSuccess)
	exists, err := s.Base.MetaDataRepo.KeyExists(s.Base.Collection.Name, s.Base.Image.Id, key)
	assert.NoError(t, err)
	assert.False(t, exists)
}
