package import_image

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	g "github.com/lejeunel/vignette/entities/group"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (im.Image, clc.Collection, clc.Collection, fk.ImageRepo, fk.CollectionRepo) {
	group := g.NewGroup(g.NewGroupId(), "dst-group")
	srcCollection := clc.NewCollection(clc.NewCollectionId(), "src-collection",
		clc.WithGroup(group.Name))
	dstCollection := clc.NewCollection(clc.NewCollectionId(), "dst-collection",
		clc.WithGroup(group.Name))
	image := im.NewImage(im.NewImageId(), srcCollection)
	imRepo := fk.NewImageRepo()
	imRepo.AddImage(image.Id, []byte{}, im.Specs{})
	imRepo.AddToCollection(image.Id, srcCollection.Name)
	clRepo := fk.CollectionRepo{}
	clRepo.Create(srcCollection)
	clRepo.Create(dstCollection)

	return image, srcCollection, dstCollection, imRepo, clRepo
}

func TestHandleAuthError(t *testing.T) {
	image, src, dst, imRepo, clRepo := Setup()
	itr := New(&imRepo, &clRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}),
	)
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId:               image.Id.String(),
			SourceCollection:      src.Name,
			DestinationCollection: dst.Name,
		},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingSourceImageShouldFail(t *testing.T) {
	p := &FakePresenter{}
	_, _, _, imRepo, clRepo := Setup()
	itr := New(&imRepo, &clRepo)
	itr.Execute(t.Context(), Request{ImageId: im.NewImageId().String()}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingDestinationCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	image, src, _, imRepo, clRepo := Setup()
	itr := New(&imRepo, &clRepo)
	itr.Execute(t.Context(), Request{
		ImageId: image.Id.String(), SourceCollection: src.Name,
		DestinationCollection: "non-existing-collection",
	}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestImageAlreadyExistsInDestinationCollectionShouldFail(t *testing.T) {
	image, src, dst, imRepo, clRepo := Setup()
	imRepo.AddToCollection(image.Id, dst.Name)
	p := &FakePresenter{}

	itr := New(&imRepo, &clRepo)
	itr.Execute(
		t.Context(),
		Request{
			SourceCollection:      src.Name,
			DestinationCollection: dst.Name,
			ImageId:               image.Id.String(),
		},
		p,
	)
	assert.True(t, p.GotDependencyErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnImageAlreadyExistsInCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	image, src, dst, imRepo, clRepo := Setup()
	imRepo.ErrOnImageExists = e.ErrInternal
	itr := New(&imRepo, &clRepo)
	itr.Execute(t.Context(), Request{
		SourceCollection: src.Name, ImageId: image.Id.String(),
		DestinationCollection: dst.Name,
	}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnAddToCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	image, src, dst, imRepo, clRepo := Setup()
	imRepo.ErrOnAddToCollection = e.ErrInternal
	itr := New(&imRepo, &clRepo)
	itr.Execute(t.Context(), Request{
		SourceCollection: src.Name,
		ImageId:          image.Id.String(), DestinationCollection: dst.Name,
	}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestImportImageInCollection(t *testing.T) {
	p := &FakePresenter{}
	image, src, dst, imRepo, clRepo := Setup()
	itr := New(&imRepo, &clRepo)
	itr.Execute(t.Context(),
		Request{
			ImageId:               image.Id.String(),
			SourceCollection:      src.Name,
			DestinationCollection: dst.Name,
		}, p)
	assert.True(t, p.GotSuccess)
	exists, err := imRepo.ImageExistsInCollection(image.Id, dst.Name)
	assert.NoError(t, err)
	assert.True(t, exists)
}
