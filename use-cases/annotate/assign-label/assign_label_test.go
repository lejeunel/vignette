package assign_label

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func CreateImage() im.Image {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	return im.NewImage(im.NewImageId(), collection)
}

func SetupAssignLabel() (Request, im.Image, lbl.Label, fk.ImageStore, fk.LabelRepo) {
	image := CreateImage()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	req := Request{
		ImageId:    image.Id.String(),
		Collection: image.Collection.Name,
		Label:      label.Name,
	}
	imageStore := fk.ImageStore{
		Existing: []im.Image{image},
	}
	labelRepo := fk.LabelRepo{Labels: []lbl.Label{label}}
	return req, image, label, imageStore, labelRepo
}

func TestHandleAuthError(t *testing.T) {
	req, _, _, store, labelRepo := SetupAssignLabel()
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&labelRepo,
		&store,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleNotFoundErrOnImageRetrieval(t *testing.T) {
	p := &FakePresenter{}
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&fk.LabelRepo{},
		&fk.ImageStore{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), Request{im.NewImageId().String(), "a-collection", "a-label"}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleInternalErrOnImageRetrieval(t *testing.T) {
	p := &FakePresenter{}
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&fk.LabelRepo{},
		&fk.ImageStore{ErrOnFind: e.ErrInternal})
	itr.Execute(t.Context(), Request{im.NewImageId().String(), "a-collection", "a-label"}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAssignNonExistingLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, _ := SetupAssignLabel()
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&fk.LabelRepo{ErrOnFind: e.ErrNotFound},
		&store)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, image, _, store, labelRepo := SetupAssignLabel()
	repo := fk.NewAnnotationRepo()
	itr := New(&repo, &labelRepo, &store)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	r, err := repo.FindImageLabels(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(r))
	assert.Equal(t, user.Id, *r[0].Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, image, _, store, labelRepo := SetupAssignLabel()
	repo := fk.NewAnnotationRepo()
	now := time.Now()
	itr := New(&repo, &labelRepo,
		&store, WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	l, err := repo.FindImageLabels(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, now, *l[0].Time)
}

func TestAssignLabelToImage(t *testing.T) {
	p := &FakePresenter{}
	req, image, label, store, labelRepo := SetupAssignLabel()
	repo := fk.NewAnnotationRepo()
	itr := New(&repo, &labelRepo, &store)
	itr.Execute(t.Context(), req, p)
	got := p.Got
	l, err := repo.FindImageLabels(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, label.Name, l[0].Label.Name)
	assert.Equal(t, got.Label, req.Label)
	assert.Equal(t, got.Collection, req.Collection)
	assert.Equal(t, got.ImageId, req.ImageId)
}

func TestAssignDuplicateLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, image, label, _, labelRepo := SetupAssignLabel()
	repo := fk.NewAnnotationRepo()
	image.AddLabel(an.NewImageLabel(label))
	store := fk.ImageStore{Existing: []im.Image{image}}
	itr := New(&repo, &labelRepo, &store)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
	r, err := repo.FindImageLabels(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(r))
}
