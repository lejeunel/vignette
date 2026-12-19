package collection

import (
	"testing"
	"time"

	s "github.com/lejeunel/vignette/adapters/db/sqlite/testing"
	clc "github.com/lejeunel/vignette/entities/collection"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestRetrieveNonExistingShouldFail(t *testing.T) {
	repo := NewCollectionRepo(s.NewInMemory())
	CreateCollection(repo, "a-collection")
	_, err := repo.Find("non-existing-collection")
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestInternalErrOnFindShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repo := NewCollectionRepo(db)
	CreateCollection(repo, "a-collection")
	db.Close()
	_, err := repo.Find("a-collection")
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestRetrieve(t *testing.T) {
	repo := NewCollectionRepo(s.NewInMemory())
	c := clc.NewCollection(clc.NewCollectionId(), "a-collection",
		clc.WithDescription("a-description"),
		clc.WithCreatedAt(time.Now()))
	repo.Create(c)
	r, err := repo.Find("a-collection")
	assert.NoError(t, err, "expected no error on find")
	assert.Equal(t, c.Name, r.Name)
	assert.Equal(t, c.Description, r.Description)
	assert.Equal(t, c.Id, r.Id)
	assert.Equal(t, r.CreatedAt.Equal(c.CreatedAt), true)
}
