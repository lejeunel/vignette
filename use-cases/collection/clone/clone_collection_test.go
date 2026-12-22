package clone

import (
	"testing"
	"time"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	"github.com/lejeunel/vignette/entities/task"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	st "github.com/lejeunel/vignette/shared/testing"
	"github.com/stretchr/testify/assert"
)

func TestSubmitTaskWithoutIdentity(t *testing.T) {
	itr, p := Setup()
	itr.Execute(t.Context(), Request{}, &p)
	assert.NotNil(t, p.GotErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleAuthErr(t *testing.T) {
	group := "my-group"
	itr, p := Setup()
	itr.Auth = fk.Auth{ErrOnAuth: e.ErrAuthorization}
	itr.Execute(
		st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{DestinationGroup: &group},
		&p,
	)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestReceiveTaskPayload(t *testing.T) {
	itr, p := Setup()
	sourceCollection := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	destinationCollection := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	itr.CollectionRepo = &fk.CollectionRepo{Existing: []clc.Collection{sourceCollection}}
	itr.Execute(st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{
			Source:      sourceCollection.Name,
			Destination: destinationCollection.Name,
		}, &p)
	assert.Equal(t, task.CollectionCloneTask.String(), p.Got.Type)
	assert.True(t, p.GotSuccess)
}

func TestCloningToAlreadyExistingCollectionShouldFail(t *testing.T) {
	itr, p := Setup()
	destinationCollection := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	itr.CollectionRepo = &fk.CollectionRepo{Existing: []clc.Collection{destinationCollection}}
	itr.Execute(
		st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{Destination: destinationCollection.Name},
		&p,
	)
	assert.Error(t, p.GotErr)
}

func TestErrorOnFindGroup(t *testing.T) {
	itr, p := Setup()
	itr.GroupRepo = &fk.GroupRepo{ErrOnFind: e.ErrNotFound}
	dstGroup := "my-group"
	itr.Execute(st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{Destination: "destination-collection", DestinationGroup: &dstGroup}, &p)
	assert.Error(t, p.GotErr)
}

type cloneTest struct {
	itr            Interactor
	p              FakePresenter
	store          *fk.ImageStore
	collectionRepo *fk.CollectionRepo
	sourceImage    im.Image
	dst            string
}

func setupCloneTest() cloneTest {
	itr, p := Setup()
	sourceCollection := clc.NewCollection(clc.NewCollectionId(), "source-collection",
		clc.WithCreatedAt(time.Now()), clc.WithGroup("a-group"), clc.WithProfile("a-profile"))
	sourceImage := im.NewImage(im.NewImageId(), sourceCollection)
	sourceImage.AddLabel(an.NewImageLabel(lbl.NewLabel(lbl.NewLabelId(), "a-label")))
	store := &fk.ImageStore{Existing: []im.Image{sourceImage}}
	itr.ImageStore = store
	collectionRepo := &fk.CollectionRepo{Existing: []clc.Collection{sourceCollection}}
	itr.CollectionRepo = collectionRepo
	itr.ImageRepo = &fk.ImageRepo{
		Images: []im.BaseImage{
			{Id: sourceImage.Id, Collection: sourceImage.Collection.Name},
		},
	}
	return cloneTest{itr, p, store, collectionRepo, sourceImage, "destination-collection"}
}

func TestCloneInheritsSourceAttributes(t *testing.T) {
	tc := setupCloneTest()
	tc.itr.Execute(st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{Source: tc.sourceImage.Collection.Name, Destination: tc.dst}, &tc.p)
	assert.Equal(t, *tc.sourceImage.Collection.Group, *tc.collectionRepo.Created.Group)
	assert.Equal(t, *tc.sourceImage.Collection.Profile, *tc.collectionRepo.Created.Profile)
	assert.NotEqual(t, tc.sourceImage.Collection.Id, tc.collectionRepo.Created.Id)
}

func TestShallowCloneByDefault(t *testing.T) {
	tc := setupCloneTest()
	tc.itr.Execute(st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{Source: tc.sourceImage.Collection.Name, Destination: tc.dst}, &tc.p)
	r, err := tc.store.Find(tc.sourceImage.Id, tc.dst)
	assert.NoError(t, err)
	assert.Zero(t, r.NumAnnotations())
}

func TestDeepClone(t *testing.T) {
	tc := setupCloneTest()
	deep := true
	tc.itr.Execute(st.CreateCtxWithUserId(t.Context(), "user@mail.com"),
		Request{Source: tc.sourceImage.Collection.Name, Destination: tc.dst, Deep: &deep}, &tc.p)
	r, err := tc.store.Find(tc.sourceImage.Id, tc.dst)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}
