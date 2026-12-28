package scroll

import (
	"fmt"
	"testing"
	"time"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (clc.Collection, im.Image, im.Image, im.Image, *fk.ImageRepo, Interactor) {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	current := im.NewImage(im.NewImageId(), collection)
	prev := im.NewImage(im.NewImageId(), collection)
	next := im.NewImage(im.NewImageId(), collection)
	other := im.NewImage(
		im.NewImageId(),
		clc.NewCollection(clc.NewCollectionId(), "other-collection"),
	)
	imRepo := fk.NewImageRepo()
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// added out of ingestion order, with an image of another collection in between
	for _, x := range []struct {
		img   im.Image
		hours time.Duration
	}{{current, 2}, {other, 1}, {next, 3}, {prev, 0}} {
		imRepo.AddImage(x.img.Id, nil, im.Specs{IngestedAt: t0.Add(x.hours * time.Hour)})
		imRepo.AddToCollection(x.img.Id, x.img.Collection.Name)
	}
	itr := New(&imRepo, &fk.FilterValidator{}, &fk.FilterValidator{})
	return collection, current, prev, next, &imRepo, itr
}

func TestErrOnInvalidImageId(t *testing.T) {
	p := &FakePresenter{}
	_, _, _, _, _, itr := Setup()
	itr.Execute(t.Context(), Request{CurrentImageId: "invalid-image-id"}, p)
	assert.Error(t, p.GotErr)
}

func TestErrOnCurrentImageExistsShouldFail(t *testing.T) {
	p := &FakePresenter{}
	_, _, _, _, imRepo, itr := Setup()
	imRepo.ErrOnImageExists = e.ErrInternal
	itr.Execute(t.Context(), Request{CurrentImageId: im.NewImageId().String()}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestNonExistingCurrentImageExistsShouldFail(t *testing.T) {
	p := &FakePresenter{}
	_, _, _, _, _, itr := Setup()
	itr.Execute(t.Context(), Request{CurrentImageId: im.NewImageId().String()}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
}

func TestErrOnFilteringStrValidation(t *testing.T) {
	p := &FakePresenter{}
	collection, current, _, _, _, itr := Setup()
	v := fk.FilterValidator{Err: e.ErrValidation}
	itr.FilterValidator = &v
	queryStr := fmt.Sprintf("collection:\"%v\"", collection.Name)
	itr.Execute(t.Context(), Request{
		CurrentImageId: current.Id.String(),
		FilterStr:      queryStr,
	}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
	assert.Equal(t, v.Got, queryStr)
}

func TestErrOnOrderingStrValidation(t *testing.T) {
	p := &FakePresenter{}
	_, current, _, _, _, itr := Setup()
	v := fk.FilterValidator{Err: e.ErrValidation}
	itr.OrderingValidator = &v
	orderStr := "ingested_at:desc"
	itr.Execute(t.Context(), Request{
		CurrentImageId: current.Id.String(),
		OrderStr:       orderStr,
	}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
	assert.Equal(t, v.Got, orderStr)
}

func TestErrOnGetAdjacent(t *testing.T) {
	p := &FakePresenter{}
	_, current, _, _, imRepo, itr := Setup()
	imRepo.ErrOnGetAdjacent = e.ErrInternal
	itr.Execute(t.Context(), Request{CurrentImageId: current.Id.String()}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestGetAdjacent(t *testing.T) {
	collection, current, prev, next, _, itr := Setup()
	filter := fmt.Sprintf("collection:\"%v\"", collection.Name)
	tests := []struct {
		order              string
		wantPrev, wantNext im.Image
	}{
		{"ingested_at", prev, next},
		{"ingested_at:desc", next, prev},
	}
	for _, tt := range tests {
		t.Run(tt.order, func(t *testing.T) {
			p := &FakePresenter{}
			itr.Execute(t.Context(), Request{
				CurrentImageId:    current.Id.String(),
				CurrentCollection: collection.Name,
				FilterStr:         filter,
				OrderStr:          tt.order,
			}, p)
			assert.True(t, p.GotSuccess)
			assert.Equal(t, tt.wantPrev.Id.String(), p.Got.Adj.Prev.Id.String())
			assert.Equal(t, tt.wantNext.Id.String(), p.Got.Adj.Next.Id.String())
		})
	}
}
