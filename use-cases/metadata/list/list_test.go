package list

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestErrorOnListShouldFail(t *testing.T) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection)
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnList = e.ErrInternal
	itr := New(&metaRepo)
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: collection.Name},
		p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotInternalErr)
}

func TestList(t *testing.T) {
	items := []m.MetaData{
		{Key: "first-key", Value: "hello"},
		{Key: "second-key", Value: 123},
	}
	id := im.NewImageId()
	repo := fk.NewMetaDataRepo()
	for _, item := range items {
		repo.Set("my-collection", id, item.Key, item.Value)
	}
	itr := New(&repo)
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: id.String(), Collection: "my-collection"},
		p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, items, p.Got.MetaData)
}
