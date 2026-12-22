package annotation

import (
	"testing"
	"time"

	s "github.com/lejeunel/vignette/adapters/db/sqlite/testing"
	a "github.com/lejeunel/vignette/entities/annotation"
	u "github.com/lejeunel/vignette/entities/user"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestInternalErrOnAddLabelShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repos := NewAnnotationTestRepos(db)
	image, collection, label := CreateAnnotableImage(repos, "a-collection", "a-label", nil)
	db.Close()
	err := repos.Annotation.AddImageLabel(
		image.Id,
		collection.Name,
		a.NewImageLabel(label),
	)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestInternalErrOnFindImageLabels(t *testing.T) {
	db := s.NewInMemory()
	repos := NewAnnotationTestRepos(db)
	image, collection, _ := CreateAnnotableImage(repos, "a-collection", "a-label", nil)
	db.Close()
	_, err := repos.Annotation.FindImageLabels(image.Id, collection.Name)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestAddAndRetrieveImageLabels(t *testing.T) {
	repos := NewAnnotationTestRepos(s.NewInMemory())
	image, collection, label := CreateAnnotableImage(repos, "a-collection", "a-label", nil)

	user := u.BaseUser{Id: "user@example.com"}
	repos.User.Create(user)
	now := time.Now()
	l := a.NewImageLabel(label)
	l.Author = &user.Id
	l.Time = &now
	repos.Annotation.AddImageLabel(image.Id, collection.Name, l)
	labels, err := repos.Annotation.FindImageLabels(image.Id, collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(labels))
	assert.NotNil(t, labels[0].Author)
	assert.Equal(t, user.Id, *labels[0].Author)
	assert.NotNil(t, labels[0].Time)
}
