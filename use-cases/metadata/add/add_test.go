package add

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
	itr := New(base.ImageStore,
		base.MetaDataRepo,
		base.StringValidator, base.ValueValidator)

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

func TestKeyValidation(t *testing.T) {
	s := Setup()
	s.Base.StringValidator.Invalid = true
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestValueValidation(t *testing.T) {
	s := Setup()
	s.Base.ValueValidator.Invalid = true
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorAddMetaData(t *testing.T) {
	s := Setup()
	s.Base.MetaDataRepo.ErrOnAdd = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotInternalErr)
}

func TestAddMetaData(t *testing.T) {
	s := Setup()
	key, value := "the-key", "the-value"
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key, Value: value,
		},
		p)
	assert.True(t, p.GotSuccess)
	got, err := s.Base.MetaDataRepo.GetValue(s.Base.Collection.Name, s.Base.Image.Id, key)
	assert.NoError(t, err)
	assert.Equal(t, value, *got)
	assert.Equal(t, 1, len(p.Got.Meta))
}
