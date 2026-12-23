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

func TestHandleAuthError(t *testing.T) {
	group := g.NewGroup(g.NewGroupId(), "dst-group")
	srcCollection := clc.NewCollection(clc.NewCollectionId(), "src-collection",
		clc.WithGroup(group.Name))
	dstCollection := clc.NewCollection(clc.NewCollectionId(), "dst-collection",
		clc.WithGroup(group.Name))

	itr := New(
		&fk.ImageRepo{},
		&fk.CollectionRepo{Collections: []clc.Collection{srcCollection, dstCollection}},
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}),
	)
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{
			ImageId:               im.NewImageId().String(),
			SourceCollection:      srcCollection.Name,
			DestinationCollection: dstCollection.Name,
		},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingSourceImageShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.ImageRepo{ErrOnImageExists: e.ErrNotFound}, &fk.CollectionRepo{})
	itr.Execute(t.Context(), Request{ImageId: im.NewImageId().String()}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingDestinationCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.ImageRepo{}, &fk.CollectionRepo{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), Request{ImageId: im.NewImageId().String()}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestImageAlreadyExistsInCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}

	group := g.NewGroup(g.NewGroupId(), "dst-group")
	source := clc.NewCollection(clc.NewCollectionId(), "source-collection",
		clc.WithGroup(group.Name))
	destination := clc.NewCollection(clc.NewCollectionId(), "destination-collection",
		clc.WithGroup(group.Name))
	srcId := im.NewImageId()
	itr := New(
		&fk.ImageRepo{Images: []im.BaseImage{{Id: srcId, Collection: destination.Name}}},
		&fk.CollectionRepo{Collections: []clc.Collection{source, destination}},
	)
	itr.Execute(
		t.Context(),
		Request{
			SourceCollection:      source.Name,
			DestinationCollection: destination.Name,
			ImageId:               srcId.String(),
		},
		p,
	)
	assert.True(t, p.GotDependencyErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnImageAlreadyExistsInCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	destination := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	source := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	itr := New(
		&fk.ImageRepo{ErrOnImageExistsInCollection: e.ErrInternal},
		&fk.CollectionRepo{Collections: []clc.Collection{destination, source}},
	)
	itr.Execute(t.Context(), Request{
		SourceCollection: source.Name, ImageId: im.NewImageId().String(),
		DestinationCollection: destination.Name,
	}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnImportShouldFail(t *testing.T) {
	p := &FakePresenter{}
	destination := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	source := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	itr := New(
		&fk.ImageRepo{ErrOnAddToCollection: e.ErrInternal},
		&fk.CollectionRepo{Collections: []clc.Collection{source, destination}},
	)
	itr.Execute(t.Context(), Request{
		SourceCollection: source.Name,
		ImageId:          im.NewImageId().String(), DestinationCollection: destination.Name,
	}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestImportImageInCollection(t *testing.T) {
	p := &FakePresenter{}
	imageId := im.NewImageId()
	collection := clc.NewCollection(clc.NewCollectionId(), "dst-collection")
	repo := &fk.ImageRepo{}
	itr := New(repo, &fk.CollectionRepo{Collections: []clc.Collection{collection}})
	itr.Execute(t.Context(),
		Request{
			ImageId:               imageId.String(),
			SourceCollection:      "src-collection",
			DestinationCollection: collection.Name,
		}, p)
	assert.True(t, p.GotSuccess)
	exists, err := repo.ImageExistsInCollection(imageId, collection.Name)
	assert.NoError(t, err)
	assert.True(t, exists)
}
