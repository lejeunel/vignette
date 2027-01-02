package modify_bbox

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

// CreateRequestAndUpdatable seeds an annotation repo with a bounding box on an
// image, and returns a request that modifies it along with the expected result.
func CreateRequestAndUpdatable() (
	Request, b.BoundingBoxUpdatables, lbl.Label, *fk.AnnotationRepo, im.BaseImage,
) {
	oldLabel := lbl.NewLabel("an-old-label")
	label := lbl.NewLabel("a-label")
	image := im.BaseImage{Id: im.NewImageId(), Collection: "a-collection"}
	bbox := b.NewBoundingBox(0.5, 0.5, 0.5, 0.5, oldLabel)
	repo := fk.NewAnnotationRepo()
	repo.AddBoundingBox(image.Id, image.Collection, bbox)
	req := Request{
		AnnotationId: bbox.Id.String(), Xc: 1, Yc: 1, Width: 1, Height: 1,
		Angle: -1, Label: label.Name,
	}
	upd := b.BoundingBoxUpdatables{
		Label: label, Xc: req.Xc,
		Yc: req.Yc, Width: req.Width, Height: req.Height, Angle: req.Angle,
	}
	return req, upd, label, &repo, image
}

func findBox(t *testing.T, repo *fk.AnnotationRepo, image im.BaseImage) b.BoundingBox {
	t.Helper()
	boxes, err := repo.FindBoundingBoxes(image.Id, image.Collection)
	assert.NoError(t, err)
	assert.Len(t, boxes, 1)
	return boxes[0]
}

func AssertUpdated(t *testing.T, expected b.BoundingBoxUpdatables, got b.BoundingBox) {
	t.Helper()
	assert.Equal(t, expected.Xc, got.Xc)
	assert.Equal(t, expected.Yc, got.Yc)
	assert.Equal(t, expected.Width, got.Width)
	assert.Equal(t, expected.Height, got.Height)
	assert.Equal(t, expected.Angle, got.Angle)
	assert.Equal(t, expected.Label, got.Label)
}

func TestHandleAuthError(t *testing.T) {
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&fk.LabelRepo{},
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		Request{AnnotationId: a.NewAnnotationId().String()},
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		&fk.LabelRepo{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(),
		Request{AnnotationId: a.NewAnnotationId().String()},
		p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrOnFindLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo, &fk.LabelRepo{ErrOnFind: e.ErrInternal})
	itr.Execute(t.Context(), Request{}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestValidationErrShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, upd, label, repo, image := CreateRequestAndUpdatable()
	req.Width = -999
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
	assert.NotEqual(t, upd.Label, findBox(t, repo, image).Label)
}

func TestNotFoundErrOnUpdateShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, _ := CreateRequestAndUpdatable()
	repo.ErrOnUpdate = e.ErrNotFound
	itr := New(repo,
		&fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestUpdateWithDefaultGroup(t *testing.T) {
	p := &FakePresenter{}
	req, upd, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	AssertUpdated(t, upd, findBox(t, repo, image))
}

func TestUpdateWithUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	box := findBox(t, repo, image)
	assert.NotNil(t, box.Author)
	assert.Equal(t, user.Id, *box.Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, image := CreateRequestAndUpdatable()
	now := time.Now()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}},
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	box := findBox(t, repo, image)
	assert.NotNil(t, box.Time)
	assert.Equal(t, now, *box.Time)
}

func TestUpdate(t *testing.T) {
	p := &FakePresenter{}
	req, upd, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	AssertUpdated(t, upd, findBox(t, repo, image))
}
