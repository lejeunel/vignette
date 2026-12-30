package update

import (
	"testing"

	im "github.com/lejeunel/vignette/entities/image"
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
	return Testing{base, New(base.CollectionRepo, base.ImageRepo,
		base.MetaDataRepo)}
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

func TestCheckExistenceOfCollectionError(t *testing.T) {
	s := Setup()
	s.Interactor.CollectionRepo = &fk.CollectionRepo{ErrOnExists: e.ErrInternal}
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestMissingCollectionShouldFail(t *testing.T) {
	s := Setup()
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String(), Collection: s.Base.Collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestCheckImageInCollectionError(t *testing.T) {
	s := Setup()
	s.Base.ImageRepo.ErrOnImageExistsInCollection = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestImageNotInCollectionShouldFail(t *testing.T) {
	s := Setup()
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestCheckExistenceOfKeyError(t *testing.T) {
	s := Setup()
	s.Base.MetaDataRepo.ErrOnKeyExists = e.ErrInternal
	p := &FakePresenter{}
	key, value := "the-key", "the-value"
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key, Value: value,
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestNonExistingKeyShouldFail(t *testing.T) {
	s := Setup()
	p := &FakePresenter{}
	key := "the-key"
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key,
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestErrorOnGetCurrentValue(t *testing.T) {
	s := Setup()
	s.Base.MetaDataRepo.ErrOnGet = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnMismatchingValueTypes(t *testing.T) {
	s := Setup()
	key := "the-key"
	s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, key, "hello")
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key, Value: 123,
		},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotValidationErr)
}

func TestErrorOnUpdate(t *testing.T) {
	s := Setup()
	key, value := "the-key", "the-value"
	newValue := "the-new-value"
	s.Base.MetaDataRepo.Add(s.Base.Collection.Name, s.Base.Image.Id, key, value)
	s.Base.MetaDataRepo.ErrOnUpdate = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key, Value: newValue,
		},
		p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestUpdate(t *testing.T) {
	s := Setup()
	key, value := "the-key", "the-value"
	newValue := "the-new-value"
	s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, key, value)
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key, Value: newValue,
		},
		p)
	assert.True(t, p.GotSuccess)
	got, err := s.Base.MetaDataRepo.GetValue(s.Base.Collection.Name, s.Base.Image.Id, key)
	assert.NoError(t, err)
	assert.Equal(t, newValue, *got)
}
