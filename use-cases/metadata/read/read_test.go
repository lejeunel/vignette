package read

import (
	"testing"

	im "github.com/lejeunel/vignette/entities/image"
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
	itr := New(base.CollectionRepo, base.ImageRepo, base.MetaDataRepo)
	return Testing{base, itr}
}

func TestCheckExistenceOfCollectionError(t *testing.T) {
	s := Setup()
	s.Base.CollectionRepo.ErrOnExists = e.ErrInternal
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
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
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
		Request{ImageId: im.NewImageId().String(), Collection: s.Base.Collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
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
		Request{ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestRead(t *testing.T) {
	s := Setup()
	value := 123
	key := "the-key"
	s.Base.MetaDataRepo.Set(s.Base.Collection.Name, s.Base.Image.Id, key, value)
	p := &FakePresenter{}
	s.Interactor.Execute(t.Context(),
		Request{
			ImageId: s.Base.Image.Id.String(), Collection: s.Base.Collection.Name,
			Key: key,
		},
		p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, value, p.Got.Data.Value)
}
