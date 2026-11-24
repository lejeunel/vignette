package update_label

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/go-image-annotator/entities/annotation"
	lbl "github.com/lejeunel/go-image-annotator/entities/label"
	u "github.com/lejeunel/go-image-annotator/entities/user"
	fk "github.com/lejeunel/go-image-annotator/fakes"
	e "github.com/lejeunel/go-image-annotator/shared/errors"
	"github.com/stretchr/testify/assert"
)

func SetupUpdateLabel() (Request, lbl.Label, fk.LabelRepo) {
	newLabel := lbl.NewLabel(lbl.NewLabelId(), "another-label")
	req := Request{Id: a.NewAnnotationId().String(), Label: newLabel.Name}
	return req, newLabel, fk.LabelRepo{Existing: []lbl.Label{newLabel}}
}

func TestHandleAuthError(t *testing.T) {
	req, _, labelRepo := SetupUpdateLabel()
	itr := New(&fk.AnnotationRepo{},
		&labelRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleErrOnFindLabel(t *testing.T) {
	p := &FakePresenter{}
	req, _, _ := SetupUpdateLabel()
	itr := New(&fk.AnnotationRepo{}, &fk.LabelRepo{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), req, p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
}

func TestHandleErrOnUpdateLabel(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo := SetupUpdateLabel()
	itr := New(&fk.AnnotationRepo{ErrOnUpdate: e.ErrNotFound}, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestAddUserIdFromContext(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo := SetupUpdateLabel()
	repo := &fk.AnnotationRepo{}
	itr := New(repo, &labelRepo)
	user := u.NewUser("user@example.com")
	ctx := u.AppendUserToContext(t.Context(), user)
	itr.Execute(ctx, req, p)
	assert.NotNil(t, repo.GotUserId)
	assert.Equal(t, user.Id, *repo.GotUserId)
}

func TestTime(t *testing.T) {
	p := &FakePresenter{}
	req, _, labelRepo := SetupUpdateLabel()
	repo := &fk.AnnotationRepo{}
	now := time.Now()
	itr := New(repo, &labelRepo,
		WithClock(clockwork.NewFakeClockAt(now)))
	itr.Execute(t.Context(), req, p)
	assert.NotNil(t, repo.GotTime)
	assert.Equal(t, now, *repo.GotTime)
}

func TestUpdateLabelNoGroup(t *testing.T) {
	p := &FakePresenter{}
	req, newLabel, labelRepo := SetupUpdateLabel()
	repo := &fk.AnnotationRepo{NoGroup: true}
	itr := New(repo, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.Equal(t, req.Id, repo.UpdatedAnnotationId.String())
	assert.Equal(t, repo.UpdatedLabelId, newLabel.Id)
}

func TestUpdateLabel(t *testing.T) {
	p := &FakePresenter{}
	req, newLabel, labelRepo := SetupUpdateLabel()
	repo := &fk.AnnotationRepo{}
	itr := New(repo, &labelRepo)
	itr.Execute(t.Context(), req, p)
	assert.Equal(t, req.Id, repo.UpdatedAnnotationId.String())
	assert.Equal(t, repo.UpdatedLabelId, newLabel.Id)
}
