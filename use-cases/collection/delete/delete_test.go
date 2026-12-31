package delete

import (
	"context"
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	grp "github.com/lejeunel/vignette/entities/group"
	im "github.com/lejeunel/vignette/entities/image"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	is "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Interactor
	Base is.TestStore
	clc.Collection
	context.Context
	*fk.EventLogger
}

func Setup(t *testing.T) Testing {
	base := is.SetupTestStore()

	group := grp.NewGroup(grp.NewGroupId(), "my-group")
	user := u.NewUser("user@mail.com", u.WithGroups([]grp.Group{group}))
	ctx := u.AppendUserToContext(t.Context(), user)
	collection := clc.NewCollection(
		clc.NewCollectionId(),
		"a-collection",
		clc.WithGroup(group.Name),
	)
	image := im.NewImage(im.NewImageId(), collection, im.WithType(im.JPEG))
	base.CollectionRepo.Create(collection)
	base.ImageRepo.AddImage(image.Id, image.Hash, image.Specs)
	base.ImageRepo.AddToCollection(image.Id, collection.Name)
	eventLogger := fk.EventLogger{}
	itr := New(
		base.ImageStore,
		base.ImageRepo,
		base.CollectionRepo,
		&fk.JobQueue{},
		&eventLogger, fk.NewLogger(),
		WithAuth(fk.Auth{}))
	return Testing{itr, base, collection, ctx, &eventLogger}
}

func TestHandleAuthError(t *testing.T) {
	s := Setup(t)
	p := &FakePresenter{}
	s.Interactor.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	s.Interactor.Execute(s.Context, s.Collection.Name, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteNonExistingCollectionShouldFail(t *testing.T) {
	s := Setup(t)
	s.Base.CollectionRepo.ErrOnFind = e.ErrNotFound
	p := &FakePresenter{}
	s.Interactor.Execute(s.Context, "non-existing-collection", p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleErrorOnDelete(t *testing.T) {
	s := Setup(t)
	s.Base.CollectionRepo.ErrOnDelete = e.ErrInternal
	p := &FakePresenter{}
	s.Interactor.Execute(s.Context, s.Collection.Name, p)
	last, _ := s.EventLogger.GetLastEvent()
	assert.NotNil(t, last.Error)
}

func TestDeleteEmptyCollection(t *testing.T) {
	s := Setup(t)
	emptyCollection := clc.NewCollection(clc.NewCollectionId(), "empty-collection")
	s.Base.CollectionRepo.Create(emptyCollection)
	p := &FakePresenter{}
	s.Interactor.Execute(s.Context, emptyCollection.Name, p)
	assert.True(t, p.GotSuccess)
}

func TestDeleteCollectionShouldAlsoDeleteImages(t *testing.T) {
	s := Setup(t)
	p := &FakePresenter{}
	s.Interactor.Execute(s.Context, s.Collection.Name, p)
	assert.True(t, p.GotSuccess)
	exists, _ := s.Base.CollectionRepo.Exists(s.Collection.Name)
	assert.False(t, exists)
	numImages, _ := s.Base.ImageRepo.Count("collection:" + s.Collection.Name)
	assert.Equal(t, int64(0), *numImages)
}
