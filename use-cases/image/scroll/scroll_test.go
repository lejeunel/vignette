package scroll

import (
	"fmt"
	"testing"
	"time"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	qu "github.com/lejeunel/vignette/modules/query"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	clc.Collection
	Current  im.Image
	Previous im.Image
	Next     im.Image
	Other    im.Image
	*fk.ImageRepo
	Interactor
	*qu.FilterParser
}

func Setup() Testing {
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
	for _, x := range []struct {
		img   im.Image
		hours time.Duration
	}{{current, 2}, {other, 1}, {next, 3}, {prev, 0}} {
		imRepo.AddImage(x.img.Id, nil, im.Specs{IngestedAt: t0.Add(x.hours * time.Hour)})
		imRepo.AddToCollection(x.img.Id, x.img.Collection.Name)
	}
	filterParser, OrderParser := fk.MakeFakeQueryParsers()
	return Testing{
		Interactor: New(&imRepo, &filterParser, &OrderParser),
		Collection: collection,
		Current:    current,
		Previous:   prev,
		Next:       next,
		Other:      other,
		ImageRepo:  &imRepo,
	}
}

func TestErrOnInvalidImageId(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(t.Context(), Request{CurrentImageId: "invalid-image-id"}, p)
	assert.Error(t, p.GotErr)
}

func TestNonExistingCurrentImageExistsShouldFail(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(t.Context(), Request{CurrentImageId: im.NewImageId().String()}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrNotFound)
}

func TestErrOnFilteringStrValidation(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(t.Context(), Request{
		CurrentImageId: s.Current.Id.String(),
		FilterStr:      "invalid%^&*",
	}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestErrOnOrderingStrValidation(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(t.Context(), Request{
		CurrentImageId: s.Current.Id.String(),
		OrderStr:       "invalid^&*(",
	}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestErrOnGetAdjacent(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.ImageRepo.ErrOnGetAdjacent = e.ErrInternal
	s.Interactor.Execute(t.Context(), Request{CurrentImageId: s.Current.Id.String()}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestGetAdjacent(t *testing.T) {
	s := Setup()
	tests := []struct {
		order              string
		wantPrev, wantNext im.Image
	}{
		{"ingested_at", s.Previous, s.Next},
		{"ingested_at:desc", s.Next, s.Previous},
	}
	for _, tt := range tests {
		t.Run(tt.order, func(t *testing.T) {
			p := &FakePresenter{}
			s.Interactor.Execute(t.Context(), Request{
				CurrentImageId:    s.Current.Id.String(),
				CurrentCollection: s.Collection.Name,
				FilterStr:         fmt.Sprintf("collection:\"%v\"", s.Collection.Name),
				OrderStr:          tt.order,
			}, p)
			assert.True(t, p.GotSuccess)
			assert.Equal(t, tt.wantPrev.Id.String(), p.Got.Adj.Prev.Id.String())
			assert.Equal(t, tt.wantNext.Id.String(), p.Got.Adj.Next.Id.String())
		})
	}
}
