package collection

import (
	"testing"

	s "github.com/lejeunel/vignette/adapters/db/sqlite/testing"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
	"github.com/stretchr/testify/assert"
)

func TestInternalErrOnCollectionCountShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repo := NewCollectionRepo(db)
	db.Close()
	_, err := repo.Count()
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestCountCollections(t *testing.T) {
	repo := NewCollectionRepo(s.NewInMemory())
	CreateCollection(repo, "a-collection")
	count, _ := repo.Count()
	assert.Equal(t, 1, int(*count))
}

func TestInternalErrOnCollectionListShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repo := NewCollectionRepo(db)
	db.Close()
	_, err := repo.List(pa.PaginationParams{})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestListCollections(t *testing.T) {
	repo := NewCollectionRepo(s.NewInMemory())
	CreateCollection(repo, "a-collection")
	CreateCollection(repo, "another-collection")
	cs, err := repo.List(pa.PaginationParams{Page: 1, PageSize: 2})
	assert.NoError(t, err)
	assert.Equal(t, 2, len(*cs))
	assert.False(t, (*cs)[0].Name == (*cs)[1].Name)
	assert.False(t, (*cs)[0].CreatedAt.Equal((*cs)[1].CreatedAt))
}
