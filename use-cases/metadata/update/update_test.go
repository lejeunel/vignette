package update

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (Interactor, clc.Collection, im.Image) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection)
	metaRepo := fk.NewMetaDataRepo()
	return New(&fk.CollectionRepo{}, &fk.ImageRepo{},
		&metaRepo), collection, image
}

func TestHandleAuthError(t *testing.T) {
	itr, collection, image := Setup()
	itr.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestCheckExistenceOfCollectionError(t *testing.T) {
	itr, collection, image := Setup()
	itr.CollectionRepo = &fk.CollectionRepo{ErrOnExists: e.ErrInternal}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestMissingCollectionShouldFail(t *testing.T) {
	itr, collection, image := Setup()
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestCheckImageInCollectionError(t *testing.T) {
	itr, collection, image := Setup()
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	itr.ImageRepo = &fk.ImageRepo{ErrOnImageExistsInCollection: e.ErrInternal}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestImageNotInCollectionShouldFail(t *testing.T) {
	itr, collection, image := Setup()
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}},
	}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestCheckExistenceOfKeyError(t *testing.T) {
	itr, collection, image := Setup()
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnKeyExists = e.ErrInternal
	itr.MetaDataRepo = &metaRepo
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}},
	}
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	p := &FakePresenter{}
	key, value := "the-key", "the-value"
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key, Value: value,
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestNonExistingKeyShouldFail(t *testing.T) {
	itr, collection, image := Setup()
	p := &FakePresenter{}
	key := "the-key"
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key,
		},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestErrorOnGetCurrentValue(t *testing.T) {
	itr, collection, _ := Setup()
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnGet = e.ErrInternal
	itr.MetaDataRepo = &metaRepo
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String(), Collection: collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnMismatchingValueTypes(t *testing.T) {
	itr, collection, image := Setup()
	key := "the-key"
	repo := fk.NewMetaDataRepo()
	repo.Set(collection.Name, image.Id, key, "hello")
	itr.MetaDataRepo = &repo
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key, Value: 123,
		},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotValidationErr)
}

func TestErrorOnUpdate(t *testing.T) {
	itr, collection, image := Setup()
	key, value := "the-key", "the-value"
	newValue := "the-new-value"
	m := fk.NewMetaDataRepo()
	m.ErrOnUpdate = e.ErrInternal
	m.Set(collection.Name, image.Id, key, value)
	itr.MetaDataRepo = &m
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}},
	}
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key, Value: newValue,
		},
		p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestUpdate(t *testing.T) {
	itr, collection, image := Setup()
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}},
	}
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	key, value := "the-key", "the-value"
	newValue := "the-new-value"
	m := fk.NewMetaDataRepo()
	m.Set(collection.Name, image.Id, key, value)
	itr.MetaDataRepo = &m
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key, Value: newValue,
		},
		p)
	assert.True(t, p.GotSuccess)
	got, err := m.GetValue(collection.Name, image.Id, key)
	assert.NoError(t, err)
	assert.Equal(t, newValue, *got)
}
