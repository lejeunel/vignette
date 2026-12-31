package slice

import (
	"testing"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	is "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
	"github.com/stretchr/testify/assert"
)

type Testing struct {
	Base       is.TestStore
	Images     []im.Image
	Collection clc.Collection
	Interactor
}

func Setup() Testing {
	base := is.SetupTestStore()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	image0 := im.NewImage(im.NewImageId(), collection, im.WithType(im.JPEG))
	image1 := im.NewImage(im.NewImageId(), collection, im.WithType(im.JPEG))
	base.CollectionRepo.Create(collection)
	base.ImageRepo.AddImage(image0.Id, image0.Hash, image0.Specs)
	base.ImageRepo.AddImage(image1.Id, image1.Hash, image1.Specs)
	base.ImageRepo.AddToCollection(image0.Id, collection.Name)
	base.ImageRepo.AddToCollection(image1.Id, collection.Name)
	itr := New(base.ImageStore, base.FilterParser, base.FilterParser, 10, 10)
	return Testing{base, []im.Image{image0, image1}, collection, itr}
}

func TestReturnPaginationInfo(t *testing.T) {
	s := Setup()
	p := &FakePresenter{}
	wantPagination := pa.Pagination{
		Page:         1,
		PageSize:     len(s.Images),
		TotalRecords: int64(len(s.Images)),
	}
	s.Interactor.Execute(
		Request{PaginationParams: pa.PaginationParams{Page: 1, PageSize: 10}},
		p,
	)
	assert.NoError(t, p.GotErr)
	assert.Equal(t, wantPagination.PageSize, p.Got.Pagination.PageSize)
	assert.Equal(t, wantPagination.Page, p.Got.Pagination.Page)
	assert.Equal(t, wantPagination.TotalRecords, p.Got.Pagination.TotalRecords)
}

func TestInvalidFilterQueryShouldFail(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(Request{FilterStr: "invalid-query^&*()"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestInvalidOrderingStrShouldFail(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	r := Request{OrderStr: "invalid-ordering-query%^&*()"}
	s.Interactor.Execute(r, p)
	assert.ErrorIs(t, p.GotErr, e.ErrValidation)
}

func TestHandleErrOnSlice(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Base.ImageRepo.ErrOnSlice = e.ErrInternal
	s.Interactor.Execute(
		Request{
			FilterStr:        "collection:my-collection",
			PaginationParams: pa.PaginationParams{PageSize: 1},
		},
		p,
	)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestListImagesWithoutFilterAndOrder(t *testing.T) {
	p := &FakePresenter{}
	s := Setup()
	s.Interactor.Execute(Request{}, p)
	assert.True(t, p.GotSuccess)
}
