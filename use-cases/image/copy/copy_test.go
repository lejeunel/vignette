package copy

import (
	"testing"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

type copyTest struct {
	itr                   Interactor
	sourceImage           im.Image
	destinationCollection clc.Collection
	p                     FakePresenter
	store                 *fk.ImageStore
	req                   Request
}

func setupCopyTest() copyTest {
	sourceCollection := clc.NewCollection(clc.NewCollectionId(), "source")
	destinationCollection := clc.NewCollection(
		clc.NewCollectionId(),
		"destination",
		clc.WithGroup("a-group"),
	)
	sourceImage := im.NewImage(im.NewImageId(), sourceCollection)
	sourceImage.AddLabel(an.NewImageLabel(lbl.NewLabel(lbl.NewLabelId(), "a-label")))
	store := &fk.ImageStore{
		Existing: []im.Image{sourceImage},
	}
	collections := &fk.CollectionRepo{
		Collections: []clc.Collection{sourceCollection, destinationCollection},
	}
	return copyTest{
		itr:                   New(store, collections),
		store:                 store,
		sourceImage:           sourceImage,
		destinationCollection: destinationCollection,
		req: Request{
			ImageId:     sourceImage.Id.String(),
			Source:      sourceCollection.Name,
			Destination: destinationCollection.Name,
		},
	}
}

func (tc *copyTest) assertNothingCopied(t *testing.T) {
	assert.False(t, tc.p.GotSuccess)
	assert.Empty(t, tc.store.ShallowCopiedToCollection)
	assert.Empty(t, tc.store.DeepCopiedToCollection)
}

func TestCopyInvalidImageIdShouldFail(t *testing.T) {
	tc := setupCopyTest()
	tc.req.ImageId = "not-an-id"
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotValidationErr)
	tc.assertNothingCopied(t)
}

func TestCopyMissingSourceImageShouldFail(t *testing.T) {
	tc := setupCopyTest()
	tc.req.ImageId = im.NewImageId().String()
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotNotFoundErr)
	tc.assertNothingCopied(t)
}

func TestCopyMissingDestinationCollectionShouldFail(t *testing.T) {
	tc := setupCopyTest()
	tc.req.Destination = "does-not-exist"
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotNotFoundErr)
	tc.assertNothingCopied(t)
}

func TestCopyHandlesAuthError(t *testing.T) {
	tc := setupCopyTest()
	tc.itr.Auth = fk.Auth{ErrOnAuth: e.ErrAuthorization}
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotAuthErr)
	tc.assertNothingCopied(t)
}

func TestCopyImageAlreadyInDestinationShouldFail(t *testing.T) {
	tc := setupCopyTest()
	tc.store.Existing = append(tc.store.Existing,
		im.NewImage(tc.sourceImage.Id, tc.destinationCollection))
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotDuplicationErr)
	tc.assertNothingCopied(t)
}

func TestCopyIntoSameCollectionShouldFail(t *testing.T) {
	tc := setupCopyTest()
	tc.req.Destination = tc.req.Source
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotDuplicationErr)
	tc.assertNothingCopied(t)
}

func TestShallowCopy(t *testing.T) {
	tc := setupCopyTest()
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotSuccess)
	id, _ := im.NewImageIdFromString(tc.req.ImageId)
	r, err := tc.store.Find(id, tc.req.Destination)
	assert.NoError(t, err)
	assert.Zero(t, r.NumAnnotations())
}

func TestDeepCopy(t *testing.T) {
	tc := setupCopyTest()
	tc.req.Deep = true
	tc.itr.Execute(t.Context(), tc.req, &tc.p)
	assert.True(t, tc.p.GotSuccess)
	id, _ := im.NewImageIdFromString(tc.req.ImageId)
	r, err := tc.store.Find(id, tc.req.Destination)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}
