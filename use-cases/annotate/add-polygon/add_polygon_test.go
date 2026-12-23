package add_polygon

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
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

func SetupAddPolygon() (Request, im.Image, lbl.Label, fk.ImageStore, fk.LabelRepo, fk.AnnotationRepo) {
	image := CreateImage()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	req := Request{
		ImageId: image.Id.String(), Collection: image.Collection.Name,
		Label: label.Name, Points: a.Points{Coordinates: [][2]float32{{0, 0}, {1, 0}, {1, 1}}},
	}
	imageStore := fk.ImageStore{
		Existing: []im.Image{image},
	}
	labelRepo := fk.LabelRepo{Existing: []lbl.Label{label}}
	annotRepo := fk.NewAnnotationRepo()
	return req, image, label, imageStore, labelRepo, annotRepo
}

func TestHandleAuthError(t *testing.T) {
	req, _, _, store, labelRepo, annotRepo := SetupAddPolygon()
	itr := New(&store,
		&annotRepo,
		&labelRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnImageRetrievalShouldFail(t *testing.T) {
	req, _, _, _, labelRepo, annotRepo := SetupAddPolygon()
	p := &FakePresenter{}
	itr := New(&fk.ImageStore{ErrOnFind: e.ErrInternal},
		&annotRepo,
		&labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, _, an := SetupAddPolygon()
	itr := New(&store,
		&an,
		&fk.LabelRepo{ErrOnFind: e.ErrInternal},
	)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnAddPolygonShouldFail(t *testing.T) {
	p := &FakePresenter{}
	an := fk.NewAnnotationRepo()
	an.ErrOnAddPoly = e.ErrInternal
	req, _, _, store, labelRepo, _ := SetupAddPolygon()
	itr := New(&store,
		&an,
		&labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddPolygon()
	itr := New(&store, &anRepo, &labelRepo)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindPolygons(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, user.Id, *r[0].Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddPolygon()
	now := time.Now()
	itr := New(&store,
		&anRepo,
		&labelRepo,
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindPolygons(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, now, *r[0].Time)
}

func TestAddPolygon(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddPolygon()
	itr := New(&store,
		&anRepo,
		&labelRepo,
	)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)

	id, _ := im.NewImageIdFromString(req.ImageId)
	r, err := anRepo.FindPolygons(id, req.Collection)
	assert.NoError(t, err)
	assert.Equal(t, r[0].Id, p.Got.Id)
	assert.Equal(t, r[0].Label.Name, req.Label)
	assert.Equal(t, r[0].Points, req.Points)
}

func TestInvalidPolygonShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo, anRepo := SetupAddPolygon()
	itr := New(&store, &anRepo, &labelRepo)
	req.Points = a.Points{Coordinates: [][2]float32{{0, 0}, {1, 1}}}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}
