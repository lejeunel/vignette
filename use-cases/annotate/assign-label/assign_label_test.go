package assign_label

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	an "github.com/lejeunel/go-image-annotator/entities/annotation"
	clc "github.com/lejeunel/go-image-annotator/entities/collection"
	im "github.com/lejeunel/go-image-annotator/entities/image"
	lbl "github.com/lejeunel/go-image-annotator/entities/label"
	u "github.com/lejeunel/go-image-annotator/entities/user"
	fk "github.com/lejeunel/go-image-annotator/fakes"
	e "github.com/lejeunel/go-image-annotator/shared/errors"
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
		Existing: []im.BaseImage{{ImageId: image.Id, Collection: image.Collection.Name}},
	}
	labelRepo := fk.LabelRepo{Existing: []lbl.Label{label}}
	return req, image, label, imageStore, labelRepo
}

func TestHandleAuthError(t *testing.T) {
	req, _, _, store, labelRepo := SetupAssignLabel()
	itr := New(&fk.AnnotationRepo{},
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
	itr := New(&fk.AnnotationRepo{},
		&fk.LabelRepo{},
		&fk.ImageStore{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), Request{im.NewImageId().String(), "a-collection", "a-label"}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleInternalErrOnImageRetrieval(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.AnnotationRepo{},
		&fk.LabelRepo{},
		&fk.ImageStore{ErrOnFind: e.ErrInternal})
	itr.Execute(t.Context(), Request{im.NewImageId().String(), "a-collection", "a-label"}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAssignNonExistingLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, _ := SetupAssignLabel()
	itr := New(&fk.AnnotationRepo{},
		&fk.LabelRepo{ErrOnFind: e.ErrNotFound},
		&store)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo := SetupAssignLabel()
	repo := &fk.AnnotationRepo{}
	itr := New(repo, &labelRepo, &store)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	assert.NotNil(t, repo.GotUserId)
	assert.Equal(t, user.Id, *repo.GotUserId)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo := SetupAssignLabel()
	repo := &fk.AnnotationRepo{}
	now := time.Now()
	itr := New(repo, &labelRepo,
		&store, WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	assert.NotNil(t, repo.GotTime)
	assert.Equal(t, now, *repo.GotTime)
}

func TestAssignLabelToImage(t *testing.T) {
	p := &FakePresenter{}
	req, image, label, store, labelRepo := SetupAssignLabel()
	repo := &fk.AnnotationRepo{}
	itr := New(repo, &labelRepo, &store)
	itr.Execute(t.Context(), req, p)
	resp := p.Got
	assert.NotNil(t, repo.AddedAnnotationId)
	assert.Equal(t, *repo.AddedAnnotationId, resp.Id)
	assert.Equal(t, resp.Label, req.Label)
	assert.Equal(t, resp.Collection, req.Collection)
	assert.Equal(t, resp.ImageId, req.ImageId)
	assert.Equal(t, repo.AddedLabelId, label.Id)
	assert.Equal(t, repo.AddedOnImageId, image.Id)
	assert.Equal(t, repo.AddedOnCollection, image.Collection.Name)
}

func TestAssignDuplicateLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, store, labelRepo := SetupAssignLabel()
	repo := &fk.AnnotationRepo{Labels: []an.ImageLabel{an.NewImageLabel(label)}}
	itr := New(repo, &labelRepo, &store)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
	assert.Equal(t, 0, repo.NumImageLabelsAdded)
}

func TestHandleErrOnFindImageLabels(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo := SetupAssignLabel()
	repo := &fk.AnnotationRepo{ErrOnFindImageLabels: e.ErrInternal}
	itr := New(repo, &labelRepo, &store)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
	assert.Equal(t, 0, repo.NumImageLabelsAdded)
}
