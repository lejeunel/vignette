package remove

import (
	"testing"

	a "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	annotationRepo := fk.NewAnnotationRepo()
	itr := New(&annotationRepo,
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(),
		a.NewAnnotationId().String(),
		p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingAnnotationShouldFail(t *testing.T) {
	p := &FakePresenter{}
	repo := fk.NewAnnotationRepo()
	itr := New(&repo)
	itr.Execute(t.Context(), a.NewAnnotationId().String(), p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestRemoveAnnotation(t *testing.T) {
	p := &FakePresenter{}
	repo := fk.NewAnnotationRepo()
	id := im.NewImageId()
	collection := "a-collection"
	box := b.NewBoundingBox(
		0,
		0,
		0,
		0,
		lbl.NewLabel("a-label"),
	)
	repo.AddBoundingBox(id, collection, box)
	itr := New(&repo)
	itr.Execute(t.Context(), box.Id.String(), p)
	assert.True(t, p.GotSuccess)
	r, err := repo.FindBoundingBoxes(id, collection)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(r))
}
