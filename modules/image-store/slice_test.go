package image_store

import (
	"testing"

	_ "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
	"github.com/stretchr/testify/assert"
)

func TestHandleErrOnSlice(t *testing.T) {
	s := Setup()
	s.ImageRepo.ErrOnSlice = e.ErrInternal
	query := "collection:my-collection"
	_, _, err := s.ImageStore.Slice(query, "", pa.PaginationParams{Page: 1, PageSize: 1})
	assert.Error(t, err)
}
