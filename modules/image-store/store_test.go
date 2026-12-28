package image_store

import (
	"bytes"
	"io"
	"testing"
	"time"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"
	q "github.com/lejeunel/vignette/modules/query"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
	"github.com/stretchr/testify/assert"
	"go.tomakado.io/dumbql/schema"
)

type TestingTransactor struct {
	Repos
}

func (m *TestingTransactor) RunInTx(
	fn func(Repos) error,
) error {
	return fn(m.Repos)
}

type Testing struct {
	ImageStore
	im.Image
	SourceCollection      clc.Collection
	DestinationCollection clc.Collection
	Data                  []byte
	*fk.ImageRepo
	*fk.CollectionRepo
	*fk.AnnotationRepo
	*fk.FileStore
}

func Setup() Testing {
	src := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	dst := clc.NewCollection(clc.NewCollectionId(), "destination-collection")

	clRepo := fk.CollectionRepo{}
	clRepo.Create(src)
	clRepo.Create(dst)

	image := im.NewImage(im.NewImageId(), src)
	meta := []m.MetaData{{Key: "first-key", Value: 123}}
	specs := im.Specs{MIMEType: "image/jpeg"}
	image.Specs = specs
	image.Meta = meta
	data := []byte("test-data")

	b := q.NewFilterParserBuilder()
	b.AddField("collection", schema.Is[string]())
	fv := b.Build()
	ov := q.NewOrderParserBuilder().AddField("ingested_at").Build()

	imRepo := fk.NewImageRepo()
	imRepo.AddImage(image.Id, data, image.Specs)
	imRepo.AddToCollection(image.Id, src.Name)

	imageLabel := an.NewImageLabel(lbl.NewLabel(lbl.NewLabelId(), "a-label"))
	user := "user@example.com"
	now := time.Now()
	imageLabel.Author = &user
	imageLabel.Time = &now
	image.AddLabel(imageLabel)

	anRepo := fk.NewAnnotationRepo()
	anRepo.AddImageLabel(image.Id, src.Name, image.Labels[0])

	metaRepo := fk.NewMetaDataRepo()
	for _, md := range image.Meta {
		metaRepo.Set(src.Name, image.Id, md.Key, md.Value)
	}
	repos := Repos{&imRepo, &clRepo, &anRepo, &metaRepo, &fk.LabelRepo{}}
	fileStore := fk.FileStore{Data: data}
	tx := TestingTransactor{repos}
	store := New(repos, &tx,
		&fileStore, &fv, &ov)
	return Testing{store, image, src, dst, data, &imRepo, &clRepo, &anRepo, &fileStore}
}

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

func TestFindImageGivesCorrectAnnotations(t *testing.T) {
	s := Setup()
	r, err := s.ImageStore.Find(s.Image.Id, s.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, s.Collection.Name, r.Collection.Name)
	assert.Equal(t, len(s.Image.Labels), len(r.Labels))
}

func TestImageReaderGivesCorrectBytes(t *testing.T) {
	s := Setup()
	r, err := s.ImageStore.Find(s.Image.Id, s.Image.Collection.Name)
	assert.NoError(t, err)
	reader, err := r.Open()
	assert.NoError(t, err)
	defer reader.Close()

	gotBytes, _ := io.ReadAll(reader)
	assert.Equal(t, true, bytes.Equal(gotBytes, s.Data))
}

func TestRetrieveSpecs(t *testing.T) {
	s := Setup()
	r, _ := s.ImageStore.Find(s.Image.Id, s.Image.Collection.Name)
	assert.Equal(t, s.Image.Specs, r.Specs)
}

func TestRetrieveMetaData(t *testing.T) {
	s := Setup()
	r, _ := s.ImageStore.Find(s.Image.Id, s.Collection.Name)
	assert.Equal(t, s.Image.Meta, r.Meta)
}

func TestShallowCopyOneImage(t *testing.T) {
	s := Setup()
	err := s.ImageStore.ShallowCopy(s.Image.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	exists, err := s.ImageRepo.ImageExistsInCollection(s.Image.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	assert.True(t, exists)
}

func TestDeepCopyOneImage(t *testing.T) {
	s := Setup()
	err := s.ImageStore.DeepCopy(s.SourceCollection.Name, s.Image.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	r, err := s.ImageStore.Find(s.Image.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}

func TestDeepCopyKeepsAuthorAndTimeWithNewId(t *testing.T) {
	s := Setup()
	err := s.ImageStore.DeepCopy(s.SourceCollection.Name, s.Image.Id, s.DestinationCollection.Name)
	r, err := s.ImageStore.Find(s.Image.Id, s.DestinationCollection.Name)
	assert.NoError(t, err)
	assert.Equal(t, s.Image.Labels[0].Author, r.Labels[0].Author)
	assert.Equal(t, s.Image.Labels[0].Time, r.Labels[0].Time)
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
	exists, err := s.ImageStore.Exists(s.Image.Id)
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestExistsOnFileStoreErrorShouldFail(t *testing.T) {
	s := Setup()
	s.ImageStore.FileStore = &fk.FileStore{ErrOnExists: e.ErrInternal}
	_, err := s.ImageStore.Exists(s.Image.Id)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestExistsOnExistingFileShouldReturnTrue(t *testing.T) {
	s := Setup()
	exists, err := s.ImageStore.Exists(s.Image.Id)
	assert.NoError(t, err)
	assert.True(t, *exists)
}
