package annotation

import (
	"testing"
	"time"

	s "github.com/lejeunel/go-image-annotator/adapters/db/sqlite/testing"
	a "github.com/lejeunel/go-image-annotator/entities/annotation"
	im "github.com/lejeunel/go-image-annotator/entities/image"

	clc "github.com/lejeunel/go-image-annotator/entities/collection"
	u "github.com/lejeunel/go-image-annotator/entities/user"
	e "github.com/lejeunel/go-image-annotator/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestInternalErrOnAddBBoxShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repos := NewAnnotationTestRepos(db)
	image, collection, label := CreateAnnotableImage(repos, "a-collection", "a-label", nil)
	bbox := a.NewBoundingBox(a.NewAnnotationId(), 1, 1, 1, 1, label)
	db.Close()
	err := repos.Annotation.AddBoundingBox(image.Id, collection.Name, bbox, nil, nil)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestInternalErrOnFindBBoxShouldFail(t *testing.T) {
	db := s.NewInMemory()
	repos := NewAnnotationTestRepos(db)
	image, collection, label := CreateAnnotableImage(repos, "a-collection", "a-label", nil)
	bbox := a.NewBoundingBox(a.NewAnnotationId(), 1, 1, 1, 1, label)
	repos.Annotation.AddBoundingBox(image.Id, collection.Name, bbox, nil, nil)
	db.Close()
	_, err := repos.Annotation.FindBoundingBoxes(image.Id, collection.Name)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func SetupBoundingBoxTest() (AnnotationTestingRepos, im.Image, clc.Collection, a.BoundingBox) {
	db := s.NewInMemory()
	repos := NewAnnotationTestRepos(db)
	labelName := "a-label"
	image, collection, label := CreateAnnotableImage(repos, "a-collection", labelName, nil)
	bbox := a.NewBoundingBox(a.NewAnnotationId(), 1, 1, 1, 1, label,
		a.WithAngle(float32(15.)))
	return repos, image, collection, bbox
}

func TestRetrieveAddedBoundingBox(t *testing.T) {
	repos, image, collection, bbox := SetupBoundingBoxTest()
	user := u.BaseUser{Id: "user@example.com"}
	repos.User.Create(user)
	now := time.Now()
	err := repos.Annotation.AddBoundingBox(image.Id, collection.Name, bbox, &user.Id, &now)
	assert.NoError(t, err)
	r, err := repos.Annotation.FindBoundingBoxes(image.Id, collection.Name)
	assert.Nil(t, err)
	assert.Equal(t, 1, len(r))
	assert.Equal(t, bbox.Label.Name, r[0].Label.Name)
	assert.Equal(t, bbox.Angle, r[0].Angle)
	assert.NotNil(t, r[0].Author)
	assert.Equal(t, user.Id, *r[0].Author)
	assert.NotNil(t, r[0].Time)
}

func TestAnnotationDoesNotExist(t *testing.T) {
	repos, _, _, _ := SetupBoundingBoxTest()
	exists, err := repos.Annotation.Exists(a.NewAnnotationId())
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestAnnotationExists(t *testing.T) {
	repos, image, collection, bbox := SetupBoundingBoxTest()
	user := u.BaseUser{Id: "user@example.com"}
	repos.User.Create(user)
	now := time.Now()
	err := repos.Annotation.AddBoundingBox(image.Id, collection.Name, bbox, &user.Id, &now)
	assert.NoError(t, err)
	exists, err := repos.Annotation.Exists(bbox.Id)
	assert.NoError(t, err)
	assert.True(t, *exists)
}
