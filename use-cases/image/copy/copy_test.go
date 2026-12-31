package copy

import (
	"fmt"
	"testing"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	is "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Interactor
	Base is.TestStore
	im.Image
	destinationCollection clc.Collection
	p                     FakePresenter
}

func (tc *Testing) countInDestination(t *testing.T) int64 {
	count, err := tc.Base.ImageRepo.Count(
		im.FilterStr(fmt.Sprintf("collection:%v", tc.destinationCollection.Name)),
	)
	assert.NoError(t, err)
	return *count
}

func (tc *Testing) assertNothingCopied(t *testing.T) {
	assert.False(t, tc.p.GotSuccess)
	assert.Equal(t, int64(0), tc.countInDestination(t))
}

func Setup() Testing {
	base := is.SetupTestStore()
	sourceCollection := clc.NewCollection(clc.NewCollectionId(), "source")
	destinationCollection := clc.NewCollection(
		clc.NewCollectionId(),
		"destination",
		clc.WithGroup("a-group"),
	)
	image := im.NewImage(im.NewImageId(), sourceCollection, im.WithType(im.JPEG))
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	base.LabelRepo.Create(label)
	image.AddLabel(an.NewImageLabel(label))
	base.CollectionRepo.Create(sourceCollection)
	base.CollectionRepo.Create(destinationCollection)
	base.ImageRepo.AddImage(image.Id, image.Hash, image.Specs)
	base.ImageRepo.AddToCollection(image.Id, sourceCollection.Name)
	base.AnnotationRepo.AddImageLabel(image.Id, sourceCollection.Name, image.Labels[0])
	return Testing{
		Interactor:            New(base.ImageStore, base.CollectionRepo),
		Base:                  base,
		Image:                 image,
		destinationCollection: destinationCollection,
		p:                     FakePresenter{},
	}
}

func TestCopyInvalidImageIdShouldFail(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(),
		Request{
			ImageId: "invalid-image-id", Source: tc.Image.Collection.Name,
			Destination: tc.destinationCollection.Name,
		},
		&tc.p)
	assert.True(t, tc.p.GotValidationErr)
	tc.assertNothingCopied(t)
}

func TestCopyMissingSourceImageShouldFail(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: im.NewImageId().String(), Source: tc.Image.Collection.Name,
		Destination: tc.destinationCollection.Name,
	},
		&tc.p)
	assert.True(t, tc.p.GotNotFoundErr)
	tc.assertNothingCopied(t)
}

func TestCopyMissingDestinationCollectionShouldFail(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: "missing-collection",
	}, &tc.p)
	assert.True(t, tc.p.GotNotFoundErr)
	tc.assertNothingCopied(t)
}

func TestCopyHandlesAuthError(t *testing.T) {
	tc := Setup()
	tc.Interactor.Auth = fk.Auth{ErrOnAuth: e.ErrAuthorization}
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: tc.destinationCollection.Name,
	}, &tc.p)
	assert.True(t, tc.p.GotAuthErr)
	tc.assertNothingCopied(t)
}

func TestCopyImageAlreadyInDestinationShouldFail(t *testing.T) {
	tc := Setup()
	tc.Base.ImageRepo.AddToCollection(tc.Image.Id, tc.destinationCollection.Name)
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: tc.destinationCollection.Name,
	}, &tc.p)
	assert.True(t, tc.p.GotDuplicationErr)
	assert.False(t, tc.p.GotSuccess)
	assert.Equal(t, int64(1), tc.countInDestination(t))
}

func TestCopyIntoSameCollectionShouldFail(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: tc.Image.Collection.Name,
	}, &tc.p)
	assert.True(t, tc.p.GotDuplicationErr)
	tc.assertNothingCopied(t)
}

func TestShallowCopy(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: tc.destinationCollection.Name,
	}, &tc.p)
	assert.True(t, tc.p.GotSuccess)
	r, err := tc.Base.ImageStore.Find(tc.Image.Id, tc.destinationCollection.Name)
	assert.NoError(t, err)
	assert.Zero(t, r.NumAnnotations())
}

func TestDeepCopy(t *testing.T) {
	tc := Setup()
	tc.Interactor.Execute(t.Context(), Request{
		ImageId: tc.Image.Id.String(), Source: tc.Image.Collection.Name,
		Destination: tc.destinationCollection.Name, Deep: true,
	}, &tc.p)
	assert.True(t, tc.p.GotSuccess)
	r, err := tc.Base.ImageStore.Find(tc.Image.Id, tc.destinationCollection.Name)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}
