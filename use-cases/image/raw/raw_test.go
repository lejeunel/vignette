package raw

import (
	"bytes"
	"io"
	"testing"

	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleErrorOnGetRaw(t *testing.T) {
	p := &FakePresenter{}
	id := im.NewImageId()
	itr := New(&fk.FileStore{ErrOnGet: e.ErrNotFound},
		&fk.ImageRepo{ImagesInfo: []im.ImageInfo{
			{Id: id, Specs: im.Specs{MIMEType: "image/jpeg"}},
		}})
	itr.Execute(id.String(), p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
	assert.False(t, p.GotSuccess)
}

func TestHandleErrorOnGetInfo(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.FileStore{}, &fk.ImageRepo{ErrOnGetInfo: e.ErrInternal})
	itr.Execute(im.NewImageId().String(), p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
	assert.False(t, p.GotSuccess)
}

func TestHandleMissingImage(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.FileStore{}, &fk.ImageRepo{})
	itr.Execute(im.NewImageId().String(), p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
	assert.False(t, p.GotSuccess)
}

func TestReadRawImage(t *testing.T) {
	p := &FakePresenter{}
	data := []byte("the-data")
	specs := im.Specs{MIMEType: "image/jpeg"}
	id := im.NewImageId()
	itr := New(&fk.FileStore{Data: data},
		&fk.ImageRepo{ImagesInfo: []im.ImageInfo{{Id: id, Specs: specs}}})
	itr.Execute(id.String(), p)
	assert.True(t, p.GotSuccess)
	r, err := io.ReadAll(p.Got)
	assert.NoError(t, err)
	assert.True(t, bytes.Equal(data, r))
	assert.Equal(t, specs.MIMEType, p.Got.Specs.MIMEType)
}
