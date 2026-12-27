package add_bbox

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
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

func SetupAddBox() (Request, im.Image, lbl.Label, fk.ImageStore, fk.LabelRepo, fk.AnnotationRepo) {
	image := CreateImage()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	req := Request{
		ImageId: image.Id.String(), Collection: image.Collection.Name,
		Label: label.Name, Xc: float32(1.0), Yc: float32(1.0), Width: float32(3.0),
		Height: float32(3.0), Angle: float32(32),
	}
	imageStore := fk.ImageStore{
		Existing: []im.Image{image},
	}
	labelRepo := fk.LabelRepo{Labels: []lbl.Label{label}}
	anRepo := fk.NewAnnotationRepo()
	return req, image, label, imageStore, labelRepo, anRepo
}

func TestHandleAuthError(t *testing.T) {
	_, image, _, store, labelRepo, anRepo := SetupAddBox()
	itr := New(&store,
		&anRepo,
		&labelRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnImageRetrievalShouldFail(t *testing.T) {
	_, _, _, _, labelRepo, anRepo := SetupAddBox()
	p := &FakePresenter{}
	itr := New(&fk.ImageStore{ErrOnFind: e.ErrInternal},
		&anRepo,
		&labelRepo)
	itr.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String()},
		p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	_, image, _, _, _, anRepo := SetupAddBox()
	p := &FakePresenter{}
	itr := New(
		&fk.ImageStore{
			Existing: []im.Image{image},
		},
		&anRepo,
		&fk.LabelRepo{ErrOnFind: e.ErrInternal},
	)
	itr.Execute(t.Context(),
		Request{ImageId: image.Id.String(), Collection: image.Collection.Name},
		p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestValidationErrShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddBox()

	itr := New(&store,
		&anRepo,
		&labelRepo)
	req.Width = -999
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnAddBoxShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, _ := SetupAddBox()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnAddBoundingBox = e.ErrInternal
	itr := New(&store,
		&annotationRepo,
		&labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddBox()
	itr := New(&store,
		&anRepo,
		&labelRepo)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindBoundingBoxes(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, user.Id, *r[0].Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddBox()
	now := time.Now()
	itr := New(&store,
		&anRepo,
		&labelRepo,
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindBoundingBoxes(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, now, *r[0].Time)
}

func TestAddBoundingBox(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddBox()
	itr := New(&store,
		&anRepo,
		&labelRepo,
	)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindBoundingBoxes(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, req.Label, r[0].Label.Name)
	assert.Equal(t, req.Xc, r[0].Xc)
}
