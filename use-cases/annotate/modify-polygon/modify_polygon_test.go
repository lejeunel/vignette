package modify_polygon

import (
	"fmt"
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

// CreateRequestAndUpdatable seeds an annotation repo with a polygon on an
// image, and returns a request that modifies it along with the expected result.
func CreateRequestAndUpdatable() (
	Request, a.PolygonUpdatables, lbl.Label, *fk.AnnotationRepo, im.BaseImage,
) {
	oldLabel := lbl.NewLabel(lbl.NewLabelId(), "an-old-label")
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	image := im.BaseImage{Id: im.NewImageId(), Collection: "a-collection"}
	oldPoints := a.Points{Coordinates: [][2]float32{{0, 0}, {0.5, 0}, {0.5, 0.5}}}
	poly := a.NewPolygon(a.NewAnnotationId(), oldPoints, oldLabel)
	repo := fk.NewAnnotationRepo()
	repo.AddPolygon(image.Id, image.Collection, poly)

	req := Request{
		AnnotationId: poly.Id.String(),
		Points:       a.Points{Coordinates: [][2]float32{{0, 0}, {1, 0}, {1, 1}}},
		Label:        label.Name,
	}
	upd := a.PolygonUpdatables{Label: label, Points: req.Points}
	return req, upd, label, &repo, image
}

func findPolygon(t *testing.T, repo *fk.AnnotationRepo, image im.BaseImage) a.Polygon {
	t.Helper()
	polys, err := repo.FindPolygons(image.Id, image.Collection)
	assert.NoError(t, err)
	assert.Len(t, polys, 1)
	return polys[0]
}

func AssertUpdated(t *testing.T, expected a.PolygonUpdatables, got a.Polygon) {
	t.Helper()
	assert.Equal(t, expected.Points, got.Points)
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

func TestErrOnFindLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo, &fk.LabelRepo{ErrOnFind: e.ErrInternal})
	itr.Execute(t.Context(), Request{}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestErrOnUpdateShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, _ := CreateRequestAndUpdatable()
	repo.ErrOnUpdate = e.ErrInternal
	itr := New(repo,
		&fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	fmt.Println(p.GotErr)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestUpdateWithDefaultGroup(t *testing.T) {
	p := &FakePresenter{}
	req, upd, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	AssertUpdated(t, upd, findPolygon(t, repo, image))
}

func TestUpdateWithUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	poly := findPolygon(t, repo, image)
	assert.NotNil(t, poly.Author)
	assert.Equal(t, user.Id, *poly.Author)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, image := CreateRequestAndUpdatable()
	now := time.Now()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}},
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	poly := findPolygon(t, repo, image)
	assert.NotNil(t, poly.Time)
	assert.Equal(t, now, *poly.Time)
}

func TestUpdate(t *testing.T) {
	p := &FakePresenter{}
	req, upd, label, repo, image := CreateRequestAndUpdatable()
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	AssertUpdated(t, upd, findPolygon(t, repo, image))
}

func TestInvalidPolygonShouldFail(t *testing.T) {
	p := &FakePresenter{}
	req, _, label, repo, image := CreateRequestAndUpdatable()
	before := findPolygon(t, repo, image)
	itr := New(repo, &fk.LabelRepo{Labels: []lbl.Label{label}})
	req.Points = a.Points{Coordinates: [][2]float32{{0, 0}, {1, 1}, {2, 2}}}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
	assert.Equal(t, before, findPolygon(t, repo, image))
}
