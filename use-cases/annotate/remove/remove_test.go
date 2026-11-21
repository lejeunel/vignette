package remove

import (
	"testing"

	a "github.com/lejeunel/go-image-annotator/entities/annotation"
	fk "github.com/lejeunel/go-image-annotator/fakes"
	e "github.com/lejeunel/go-image-annotator/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(&fk.AnnotationRepo{},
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
	itr := New(&fk.AnnotationRepo{})
	itr.Execute(t.Context(), a.NewAnnotationId().String(), p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestInternalErrShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.AnnotationRepo{Err: e.ErrInternal})
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestRemoveBoxWithNoGroup(t *testing.T) {
	p := &FakePresenter{}
	annotationId := a.NewAnnotationId()
	repo := &fk.AnnotationRepo{NoGroup: true, ExistingAnnotations: []a.AnnotationId{annotationId}}
	itr := New(repo)
	itr.Execute(t.Context(), annotationId.String(), p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, annotationId, repo.GotRemovedAnnotation)
}

func TestRemoveAnnotation(t *testing.T) {
	p := &FakePresenter{}
	annotationId := a.NewAnnotationId()
	repo := &fk.AnnotationRepo{ExistingAnnotations: []a.AnnotationId{annotationId}}
	itr := New(repo)
	itr.Execute(t.Context(), annotationId.String(), p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, annotationId, repo.GotRemovedAnnotation)
}
