package delete

import (
	"testing"

	clc "github.com/lejeunel/go-image-annotator/entities/collection"
	im "github.com/lejeunel/go-image-annotator/entities/image"
	fk "github.com/lejeunel/go-image-annotator/fakes"
	e "github.com/lejeunel/go-image-annotator/shared/errors"
	"github.com/stretchr/testify/assert"
)

func SetupDelete() (Request, im.BaseImage) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection)
	req := Request{ImageId: image.Id.String(), Collection: collection.Name}
	return req, im.BaseImage{ImageId: image.Id, Collection: collection.Name}
}

func TestHandleAuthError(t *testing.T) {
	req, existing := SetupDelete()
	itr := New(&fk.ImageStore{Existing: []im.BaseImage{existing}},
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingResourceShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.ImageStore{ErrOnFind: e.ErrNotFound})
	itr.Execute(t.Context(), Request{ImageId: im.NewImageId().String()}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnIdParsing(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.ImageStore{})
	itr.Execute(t.Context(), Request{ImageId: "invalid-id"}, p)
	assert.True(t, p.GotValidationErr)
	assert.False(t, p.GotSuccess)
}

func TestErrorOnDelete(t *testing.T) {
	p := &FakePresenter{}
	req, existing := SetupDelete()
	itr := New(&fk.ImageStore{ErrOnDelete: e.ErrInternal, Existing: []im.BaseImage{existing}})
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestDelete(t *testing.T) {
	p := &FakePresenter{}
	req, existing := SetupDelete()
	s := fk.ImageStore{Existing: []im.BaseImage{existing}}
	itr := New(&s)
	itr.Execute(t.Context(), req, p)
	assert.True(t, p.GotSuccess)
	assert.NotNil(t, s.DeletedId)
}
