package find

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	is "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Interactor
	Base is.TestStore
	im.Image
}

func Setup() Testing {
	base := is.SetupTestStore()
	sourceCollection := clc.NewCollection(clc.NewCollectionId(), "source")
	image := im.NewImage(im.NewImageId(), sourceCollection, im.WithType(im.JPEG))
	base.CollectionRepo.Create(sourceCollection)
	base.ImageRepo.AddImage(image.Id, image.Hash, image.Specs)
	base.ImageRepo.AddToCollection(image.Id, sourceCollection.Name)
	return Testing{
		Interactor: New(base.ImageStore),
		Base:       base,
		Image:      image,
	}
}

func TestHandleErrorOnFind(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(Request{ImageId: im.NewImageId().String(), Collection: "a-collection"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
	assert.False(t, p.GotSuccess)
}

func TestFindImageGivesCorrectIdAndCollection(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(Request{
		ImageId:    s.Image.Id.String(),
		Collection: s.Image.Collection.Name,
	}, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, p.Got.Id, s.Image.Id, "id")
	assert.Equal(t, p.Got.Collection.Name, s.Image.Collection.Name, "collection name")
}
