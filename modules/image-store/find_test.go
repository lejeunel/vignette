package image_store

import (
	"bytes"
	"testing"
	"time"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
	st "github.com/lejeunel/vignette/shared/testing"
	"github.com/stretchr/testify/assert"
)

type TestingFind struct {
	TestStore
	im.Image
	lbl.Label
	ImageData []byte
}

func SetupFind() TestingFind {
	ts := SetupTestStore()

	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	ts.LabelRepo.Create(label)

	src := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	ts.CollectionRepo.Create(src)

	imageInSource := im.NewImage(im.NewImageId(), src, im.WithType(im.JPEG))
	imageInSource.AddMeta("first-key", 123)
	sourceImageData := st.TestJPGImage

	hasher := ts.NewHasher()
	hasher.Write(sourceImageData)

	ts.ImageRepo.AddImage(imageInSource.Id, hasher.Sum(nil), imageInSource.Specs)
	ts.ImageRepo.AddToCollection(imageInSource.Id, src.Name)
	fname, _ := imageInSource.Filename()
	ts.FileStore.Store(*fname, bytes.NewBuffer(sourceImageData))

	imageLabel := an.NewImageLabel(label)
	user := "user@example.com"
	now := time.Now()
	imageLabel.Author = &user
	imageLabel.Time = &now
	imageInSource.AddLabel(imageLabel)

	ts.AnnotationRepo.AddImageLabel(imageInSource.Id, src.Name, imageInSource.Labels[0])

	for _, md := range imageInSource.Meta {
		ts.MetaDataRepo.Set(src.Name, imageInSource.Id, md.Key, md.Value)
	}
	return TestingFind{
		ts,
		imageInSource, label, sourceImageData,
	}
}

func TestNonExistingCollectionShouldFail(t *testing.T) {
	s := SetupFind()
	s.CollectionRepo.ErrOnFind = e.ErrNotFound
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	s := SetupFind()
	s.AnnotationRepo.ErrOnFindImageLabels = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindBoundingBoxesShouldFail(t *testing.T) {
	s := SetupFind()
	s.AnnotationRepo.ErrOnFindBoundingBoxes = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindPolygonsShouldFail(t *testing.T) {
	s := SetupFind()
	s.AnnotationRepo.ErrOnFindPolygons = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnImageExistsInCollectionShouldFail(t *testing.T) {
	s := SetupFind()
	s.ImageRepo.ErrOnImageExistsInCollection = e.ErrInternal
	_, err := s.ImageStore.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestPaginateNonExistingCollectionShouldFail(t *testing.T) {
	s := SetupFind()
	_, _, err := s.ImageStore.PaginateCollection(
		"non-existing-collection",
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Error(t, err)
}

func TestPaginateCollection(t *testing.T) {
	s := SetupFind()
	images, _, _ := s.ImageStore.PaginateCollection(
		s.Image.Collection.Name,
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Equal(t, 1, len(images))
}

func TestExistsOnMissingFileShouldReturnFalse(t *testing.T) {
	s := SetupFind()
	s.ImageStore.FileStore = &fk.FileStore{}
	exists, err := s.ImageStore.Exists(s.Image.Id)
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestExistsOnFileStoreErrorShouldFail(t *testing.T) {
	s := SetupFind()
	s.ImageStore.FileStore = &fk.FileStore{ErrOnExists: e.ErrInternal}
	_, err := s.ImageStore.Exists(s.Image.Id)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestExistsOnExistingFileShouldReturnTrue(t *testing.T) {
	s := SetupFind()
	exists, err := s.ImageStore.Exists(s.Image.Id)
	assert.NoError(t, err)
	assert.True(t, *exists)
}

func TestHandleErrOnSlice(t *testing.T) {
	s := SetupFind()
	s.ImageRepo.ErrOnSlice = e.ErrInternal
	query := "collection:my-collection"
	_, _, err := s.ImageStore.Slice(query, "", pag.PaginationParams{Page: 1, PageSize: 1})
	assert.Error(t, err)
}
