package add_bbox

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	clc "github.com/lejeunel/go-image-annotator/entities/collection"
	g "github.com/lejeunel/go-image-annotator/entities/group"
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

func SetupAddBox() (Request, im.Image, lbl.Label, fk.ImageStore, fk.LabelRepo) {
	image := CreateImage()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	req := Request{
		ImageId: image.Id.String(), Collection: image.Collection.Name,
		Label: label.Name, Xc: float32(1.0), Yc: float32(1.0), Width: float32(3.0),
		Height: float32(3.0), Angle: float32(32),
	}
	imageStore := fk.ImageStore{
		Existing: []im.BaseImage{{ImageId: image.Id, Collection: image.Collection.Name}},
	}
	labelRepo := fk.LabelRepo{Existing: []lbl.Label{label}}
	return req, image, label, imageStore, labelRepo
}

func TestHandleAuthError(t *testing.T) {
	_, image, _, store, labelRepo := SetupAddBox()
	group := g.NewGroup(g.NewGroupId(), "my-group")
	image.Collection.Group = &group.Name
	itr := New(&store,
		&fk.AnnotationRepo{},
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
	p := &FakePresenter{}
	itr := New(&fk.ImageStore{ErrOnFind: e.ErrInternal},
		&fk.AnnotationRepo{},
		&fk.LabelRepo{})
	itr.Execute(t.Context(),
		Request{ImageId: im.NewImageId().String()},
		p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	image := CreateImage()
	itr := New(
		&fk.ImageStore{
			Existing: []im.BaseImage{{ImageId: image.Id, Collection: image.Collection.Name}},
		},
		&fk.AnnotationRepo{},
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
	req, _, _, store, labelRepo := SetupAddBox()

	itr := New(&store,
		&fk.AnnotationRepo{},
		&labelRepo)
	req.Width = -999
	itr.Execute(t.Context(), req, p)

	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnAddBoxShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo := SetupAddBox()
	itr := New(&store,
		&fk.AnnotationRepo{ErrOnAddBoundingBox: e.ErrInternal},
		&labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, store, labelRepo := SetupAddBox()
	repo := &fk.AnnotationRepo{}
	itr := New(&store,
		repo,
		&labelRepo)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	assert.NotNil(t, repo.GotUserId)
	assert.Equal(t, user.Id, *repo.GotUserId)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	repo := &fk.AnnotationRepo{}
	req, _, _, store, labelRepo := SetupAddBox()
	now := time.Now()
	itr := New(&store,
		repo,
		&labelRepo,
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	assert.NotNil(t, repo.GotTime)
	assert.Equal(t, now, *repo.GotTime)
}

func TestAddBoundingBox(t *testing.T) {
	p := &FakePresenter{}
	repo := fk.AnnotationRepo{}
	req, image, _, store, labelRepo := SetupAddBox()
	itr := New(&store,
		&repo,
		&labelRepo,
	)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	assert.NotNil(t, repo.AddedAnnotationId)
	assert.Equal(t, *repo.AddedAnnotationId, p.Got.Id)
	assert.Equal(t, req.ImageId, repo.GotImageId.String())
	assert.Equal(t, image.Collection.Name, repo.GotCollection)
	assert.Equal(t, req.Label, repo.GotBox.Label.Name)
	assert.Equal(t, req.Xc, repo.GotBox.Xc)
	assert.Equal(t, req.Yc, repo.GotBox.Yc)
	assert.Equal(t, req.Width, repo.GotBox.Width)
	assert.Equal(t, req.Height, repo.GotBox.Height)
	assert.Equal(t, req.Angle, repo.GotBox.Angle)
}
