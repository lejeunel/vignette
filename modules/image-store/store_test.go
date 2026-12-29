package image_store

import (
	"testing"

	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
	"github.com/stretchr/testify/assert"
)

func TestNonExistingCollectionShouldFail(t *testing.T) {
	s := Setup()
	s.CollectionRepo.ErrOnFind = e.ErrNotFound
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	s := Setup()
	s.AnnotationRepo.ErrOnFindImageLabels = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindBoundingBoxesShouldFail(t *testing.T) {
	s := Setup()
	s.AnnotationRepo.ErrOnFindBoundingBoxes = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindPolygonsShouldFail(t *testing.T) {
	s := Setup()
	s.AnnotationRepo.ErrOnFindPolygons = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnImageExistsInCollectionShouldFail(t *testing.T) {
	s := Setup()
	s.ImageRepo.ErrOnImageExistsInCollection = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestShallowCopyOneImage(t *testing.T) {
	s := Setup()
	err := s.ImageStore.ShallowCopy(s.ImageInSource.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	exists, err := s.ImageRepo.ImageExistsInCollection(
		s.ImageInSource.Id,
		s.DestinationCollection.Name,
	)
	assert.NoError(t, err)
	assert.True(t, exists)
}

func TestDeepCopyOneImage(t *testing.T) {
	s := Setup()
	err := s.ImageStore.DeepCopy(
		s.SourceCollection.Name,
		s.ImageInSource.Id,
		s.DestinationCollection.Name,
	)
	assert.NoError(t, err)
	r, err := s.ImageStore.Find(s.ImageInSource.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}

func TestDeepCopyKeepsAuthorAndTimeWithNewId(t *testing.T) {
	s := Setup()
	err := s.ImageStore.DeepCopy(
		s.SourceCollection.Name,
		s.ImageInSource.Id,
		s.DestinationCollection.Name,
	)
	r, err := s.ImageStore.Find(s.ImageInSource.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	assert.Equal(t, s.ImageInSource.Labels[0].Author, r.Labels[0].Author)
	assert.Equal(t, s.ImageInSource.Labels[0].Time, r.Labels[0].Time)
}

func TestPaginateNonExistingCollectionShouldFail(t *testing.T) {
	s := Setup()
	_, _, err := s.ImageStore.PaginateCollection(
		"non-existing-collection",
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Error(t, err)
}

func TestPaginateCollection(t *testing.T) {
	s := Setup()
	images, _, _ := s.ImageStore.PaginateCollection(
		s.SourceCollection.Name,
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Equal(t, 1, len(images))
}

func TestExistsOnMissingFileShouldReturnFalse(t *testing.T) {
	s := Setup()
	s.ImageStore.FileStore = &fk.FileStore{Missing: true}
	exists, err := s.ImageStore.Exists(s.ImageInSource.Id)
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestExistsOnFileStoreErrorShouldFail(t *testing.T) {
	s := Setup()
	s.ImageStore.FileStore = &fk.FileStore{ErrOnExists: e.ErrInternal}
	_, err := s.ImageStore.Exists(s.ImageInSource.Id)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestExistsOnExistingFileShouldReturnTrue(t *testing.T) {
	s := Setup()
	exists, err := s.ImageStore.Exists(s.ImageInSource.Id)
	assert.NoError(t, err)
	assert.True(t, *exists)
}
