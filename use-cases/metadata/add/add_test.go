package add

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (Interactor, im.Image) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection)
	metaRepo := fk.NewMetaDataRepo()
	itr := New(&fk.ImageStore{
		Existing: []im.Image{image},
	},
		&metaRepo,
		&fk.StringValidator{},
		&fk.ValueValidator{})

	return itr, image
}

func TestHandleAuthError(t *testing.T) {
	itr, image := Setup()
	itr.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestKeyValidation(t *testing.T) {
	itr, image := Setup()
	itr.KeyValidator = &fk.StringValidator{Invalid: true}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestValueValidation(t *testing.T) {
	itr, image := Setup()
	itr.ValueValidator = &fk.ValueValidator{Invalid: true}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorAddMetaData(t *testing.T) {
	itr, image := Setup()
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnAdd = e.ErrInternal
	itr.MetaDataRepo = &metaRepo
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotInternalErr)
}

func TestAddMetaData(t *testing.T) {
	itr, image := Setup()
	key, value := "the-key", "the-value"
	s := &fk.ImageStore{Existing: []im.Image{image}}
	m := fk.NewMetaDataRepo()
	itr.MetaDataRepo = &m
	itr.ImageStore = s
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId: image.Id.String(), Collection: image.Collection.Name,
			Key: key, Value: value,
		},
		p)
	assert.True(t, p.GotSuccess)
	got, err := m.GetValue(image.Collection.Name, image.Id, key)
	assert.NoError(t, err)
	assert.Equal(t, value, *got)
	assert.Equal(t, 1, len(p.Got.Meta))
}
