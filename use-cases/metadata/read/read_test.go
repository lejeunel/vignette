package read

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
	return New(&fk.CollectionRepo{Collections: []clc.Collection{collection}},
		&fk.ImageRepo{Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}}},
		&fk.MetaDataRepo{}), collection, image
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
	itr.MetaDataRepo = &fk.MetaDataRepo{ErrOnKeyExists: e.ErrInternal}
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: collection.Name}},
	}
	itr.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	p := &FakePresenter{}
	key := "the-key"
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key,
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
	itr.MetaDataRepo = &fk.MetaDataRepo{ErrOnGet: e.ErrInternal}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String(), Collection: collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestRead(t *testing.T) {
	itr, collection, image := Setup()
	value := 123
	key := "the-key"
	itr.MetaDataRepo = &fk.MetaDataRepo{ReturnValue: value, ExistingKeys: []string{key}}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: collection.Name,
			Key: key,
		},
		p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, value, p.Got.Data.Value)
}
