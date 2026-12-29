package delete

import (
	"testing"

	an "github.com/lejeunel/vignette/entities/annotation"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(
		&fk.LabelRepo{},
		&fk.AnnotationRepo{},
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}),
	)
	p := &FakePresenter{}
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteLabelWithAssociatedAnnotationShouldFail(t *testing.T) {
	p := &FakePresenter{}
	lr := fk.LabelRepo{}
	ar := fk.NewAnnotationRepo()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	lr.Create(label)
	ar.AddImageLabel(im.NewImageId(), "a-collection", an.NewImageLabel(label))
	itr := New(&lr, &ar)
	itr.Execute(t.Context(), label.Name, p)
	assert.True(t, p.GotDependencyErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleInternalErrOnIsUsed(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.LabelRepo{}, &fk.AnnotationRepo{ErrOnIsUsed: e.ErrInternal})
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleInternalErrOnExists(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.LabelRepo{ErrOnExists: e.ErrInternal}, &fk.AnnotationRepo{})
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestDeletingMissingLabelShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.LabelRepo{}, &fk.AnnotationRepo{})
	itr.Execute(t.Context(), "a-label", p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteLabel(t *testing.T) {
	p := &FakePresenter{}
	lr := fk.LabelRepo{}
	label := lbl.NewLabel(lbl.NewLabelId(), "my-label")
	lr.Create(label)
	itr := New(&lr, &fk.AnnotationRepo{})
	itr.Execute(t.Context(), "my-label", p)
	assert.True(t, p.GotSuccess)
}
