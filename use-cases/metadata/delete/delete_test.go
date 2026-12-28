package delete

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	g "github.com/lejeunel/vignette/entities/group"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (Interactor, clc.Collection, im.Image, g.Group) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection)
	group := g.NewGroup(g.NewGroupId(), "my-group")
	metaRepo := fk.NewMetaDataRepo()
	itr := New(&fk.CollectionRepo{}, &metaRepo)
	return itr, collection, image, group
}

func TestHandleAuthError(t *testing.T) {
	itr, collection, image, _ := Setup()
	itr.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	itr.CollectionRepo = &fk.CollectionRepo{}
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnKeyExistsShouldFail(t *testing.T) {
	itr, collection, image, _ := Setup()
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnKeyExists = e.ErrInternal
	itr.MetaDataRepo = &metaRepo
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name, Key: "the-key"},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
	assert.False(t, p.GotSuccess)
}

func TestFailOnNonExistingKey(t *testing.T) {
	itr, collection, image, _ := Setup()
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name, Key: "the-key"},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnDelete(t *testing.T) {
	itr, collection, image, _ := Setup()
	key := "the-key"
	repo := fk.NewMetaDataRepo()
	repo.ErrOnDelete = e.ErrInternal
	repo.Set(collection.Name, image.Id, key, "the-value")
	itr.MetaDataRepo = &repo
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name, Key: key},
		p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
	assert.False(t, p.GotSuccess)
}

func TestDelete(t *testing.T) {
	itr, collection, image, _ := Setup()
	key := "the-key"
	m := fk.NewMetaDataRepo()
	m.Set(collection.Name, image.Id, key, "the-value")
	itr.MetaDataRepo = &m
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name, Key: key},
		p)
	assert.True(t, p.GotSuccess)
	exists, err := m.KeyExists(collection.Name, image.Id, key)
	assert.NoError(t, err)
	assert.False(t, exists)
}
