package ingest

import (
	"bytes"
	"context"
	"testing"

	ev "github.com/lejeunel/vignette/entities/event"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	ai "github.com/lejeunel/vignette/modules/archive-ingester"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup(t *testing.T) (Interactor, ai.ArchiveTesting, context.Context) {
	ai := ai.Setup()
	itr := New(&ai.ArchiveIngester,
		ai.CollectionRepo,
		ai.FileStore, &fk.EventLogger{}, fk.NewLogger(), &fk.JobQueue{},
		100)
	ctx := u.AppendUserToContext(t.Context(), u.NewUser("user@mail.com"))

	return itr, ai, ctx
}

func TestHandleAuthError(t *testing.T) {
	itr, s, ctx := Setup(t)
	itr.Auth = &fk.Auth{ErrOnAuth: e.ErrAuthorization}
	p := &FakePresenter{}
	itr.Execute(ctx, Request{Collection: s.Collection.Name}, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestNonExistingCollectionShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr, _, ctx := Setup(t)
	itr.Execute(ctx, Request{Collection: "non-existing-collection"}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestArchiveIsStored(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	tfs := fk.FileStore{}
	itr.TemporaryFileStore = &tfs
	data := []byte("test")
	itr.Execute(ctx,
		Request{Reader: bytes.NewReader(data), Collection: s.Collection.Name}, p)
	assert.Equal(t, true, bytes.Equal(tfs.GotData, data))
	assert.True(t, p.GotSuccess)
}

func TestTaskIsInitializedAndPending(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	el := fk.EventLogger{}
	itr.IEventLogger = &el
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	assert.True(t, el.InitializedTask)
	assert.Equal(t, ev.PendingTask, el.Events[0].State)
	assert.True(t, p.GotSuccess)
}

func TestIngestBatch(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	numImages, _ := s.ImageRepo.Count("")
	assert.Equal(t, int64(2), *numImages)
}

func TestArchiveIsDeleted(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	tfs := &fk.FileStore{}
	itr.TemporaryFileStore = tfs
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	assert.Equal(t, 1, tfs.NumDeletedItems)
}

func TestFailedIngestionIsLogged(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	el := fk.EventLogger{}
	itr.IEventLogger = &el
	s.SpecsDetector.Err = e.ErrInternal
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	assert.Equal(t, ev.FailedTask, el.Events[len(el.Events)-1].State)
}

func TestTooManyBytesShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	el := fk.EventLogger{}
	itr.IEventLogger = &el
	itr.MaxMB = int64(0)
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	assert.False(t, p.GotSuccess)
	assert.True(t, p.GotValidationErr)
}

func TestIngest(t *testing.T) {
	p := &FakePresenter{}
	itr, s, ctx := Setup(t)
	el := fk.EventLogger{}
	itr.IEventLogger = &el
	itr.Execute(ctx,
		Request{
			Reader:     s.Reader,
			Collection: s.Collection.Name,
		}, p)
	assert.Equal(t, ev.DoneTask, el.Events[len(el.Events)-1].State)
}
