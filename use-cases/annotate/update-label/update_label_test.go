package update_label

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func SetupUpdateLabel() (Request, lbl.Label, fk.LabelRepo, *fk.AnnotationRepo, im.BaseImage) {
	oldLabel := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	newLabel := lbl.NewLabel(lbl.NewLabelId(), "another-label")
	image := im.BaseImage{Id: im.NewImageId(), Collection: "a-collection"}
	bbox := a.NewBoundingBox(a.NewAnnotationId(), 1, 1, 1, 1, oldLabel)
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.AddBoundingBox(image.Id, image.Collection, bbox)
	req := Request{Id: bbox.Id.String(), Label: newLabel.Name}
	return req, newLabel, fk.LabelRepo{
		Labels: []lbl.Label{oldLabel, newLabel},
	}, &annotationRepo, image
}

func findBox(t *testing.T, repo *fk.AnnotationRepo, image im.BaseImage) a.BoundingBox {
	t.Helper()
	boxes, err := repo.FindBoundingBoxes(image.Id, image.Collection)
	assert.NoError(t, err)
	assert.Len(t, boxes, 1)
	return boxes[0]
}

func TestHandleAuthError(t *testing.T) {
	req, _, labelRepo, repo, _ := SetupUpdateLabel()
	itr := New(repo,
		&labelRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleErrOnFindLabel(t *testing.T) {
	p := &FakePresenter{}
	req, _, _, repo, _ := SetupUpdateLabel()
	itr := New(repo, &fk.LabelRepo{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), req, p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
}

func TestHandleErrOnUpdateLabel(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo, repo, _ := SetupUpdateLabel()
	repo.ErrOnUpdate = e.ErrNotFound
	itr := New(repo, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo, repo, image := SetupUpdateLabel()
	itr := New(repo, &labelRepo)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	box := findBox(t, repo, image)
	assert.NotNil(t, box.Author)
	assert.Equal(t, user.Id, *box.Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo, repo, image := SetupUpdateLabel()
	now := time.Now()
	itr := New(repo, &labelRepo,
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	box := findBox(t, repo, image)
	assert.NotNil(t, box.Time)
	assert.Equal(t, now, *box.Time)
}

func TestUpdateLabelNoGroup(t *testing.T) {
	p := &FakePresenter{}
	req, newLabel, labelRepo, repo, image := SetupUpdateLabel()
	repo.NoGroup = true
	itr := New(repo, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, newLabel, findBox(t, repo, image).Label)
}

func TestUpdateLabel(t *testing.T) {
	p := &FakePresenter{}
	req, newLabel, labelRepo, repo, image := SetupUpdateLabel()
	itr := New(repo, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, newLabel, findBox(t, repo, image).Label)
}
