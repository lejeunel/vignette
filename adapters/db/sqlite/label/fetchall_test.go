package label

import (
	"testing"

	s "github.com/lejeunel/vignette/adapters/db/sqlite/testing"
	l "github.com/lejeunel/vignette/entities/label"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestInternalErrOnFetchAll(t *testing.T) {
	db := s.NewInMemory()
	repo := NewLabelRepo(db)
	db.Close()
	_, err := repo.FetchAll()
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestFetchAll(t *testing.T) {
	repo := NewLabelRepo(s.NewInMemory())
	repo.Create(l.NewLabel(l.NewLabelId(), "first-label"))
	repo.Create(l.NewLabel(l.NewLabelId(), "second-label"))
	labels, _ := repo.FetchAll()
	assert.Equal(t, 2, len(labels))
}
