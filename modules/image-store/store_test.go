package image_store

import (
	"bytes"
	"io"
	"testing"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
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

func SetupRepos(image im.Image) Repos {
	annotationRepo := fk.NewAnnotationRepo()
	return Repos{
		&fk.ImageRepo{
			ImagesInfo: []im.ImageInfo{{Id: image.Id, Specs: image.Specs}},
			Images: []im.BaseImage{
				{Id: image.Id, Collection: image.Collection.Name},
			},
		},
		&fk.CollectionRepo{
			Collections: []clc.Collection{image.Collection},
		},
		&annotationRepo,
		&fk.MetaDataRepo{ReturnList: image.Meta},
		&fk.LabelRepo{},
	}
}

func Setup() (ImageStore, clc.Collection, im.Image, []byte) {
	collection := clc.NewCollection(clc.NewCollectionId(), "the-collection")
	image := im.NewImage(im.NewImageId(), collection)
	meta := []m.MetaData{{Key: "first-key", Value: 123}}
	specs := im.Specs{MIMEType: "image/jpeg"}
	image.Specs = specs
	image.Meta = meta
	data := []byte("test-data")
	b := q.NewFilterParserBuilder()
	b.AddField("collection", schema.Is[string]())
	fv := b.Build()
	ov := q.NewOrderParserBuilder().AddField("ingested_at").Build()
	repos := SetupRepos(image)
	store := New(repos, &TestingTransactor{repos},
		&fk.FileStore{Data: data}, &fv, &ov)
	return store, collection, image, data
}

func SetupCopy() (ImageStore, clc.Collection, im.Image, clc.Collection, *fk.ImageRepo, *fk.AnnotationRepo) {
	store, _, _, _ := Setup()
	srcCollection := clc.NewCollection(clc.NewCollectionId(), "src")
	dstCollection := clc.NewCollection(clc.NewCollectionId(), "dst")
	image := im.NewImage(im.NewImageId(), srcCollection)
	imageLabel := an.NewImageLabel(lbl.NewLabel(lbl.NewLabelId(), "a-label"))
	user := "user@example.com"
	now := time.Now()
	imageLabel.Author = &user
	imageLabel.Time = &now
	image.AddLabel(imageLabel)
	imrepo := fk.ImageRepo{
		Images: []im.BaseImage{{Id: image.Id, Collection: srcCollection.Name}},
		ImagesInfo: []im.ImageInfo{
			{Id: image.Id, Specs: im.Specs{MIMEType: "image/jpeg"}},
		},
	}
	anrepo := fk.NewAnnotationRepo()
	anrepo.AddImageLabel(image.Id, srcCollection.Name, image.Labels[0])
	repos := Repos{
		ImageRepo: &imrepo,
		CollectionRepo: &fk.CollectionRepo{
			Collections: []clc.Collection{srcCollection, dstCollection},
		},
		AnnotationRepo: &anrepo,
		MetaRepo:       &fk.MetaDataRepo{},
	}
	transactor := TestingTransactor{repos}
	store.Transactor = &transactor
	store.Repos = repos
	return store, srcCollection, image, dstCollection, &imrepo, &anrepo
}

func TestNonExistingCollectionShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.CollectionRepo = &fk.CollectionRepo{ErrOnFind: e.ErrNotFound}
	_, err := s.Find(im.NewImageId(), "a-collection")
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnFindImageLabels = e.ErrInternal
	s.AnnotationRepo = &annotationRepo
	_, err := s.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindBoundingBoxesShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnFindBoundingBoxes = e.ErrInternal
	s.AnnotationRepo = &annotationRepo
	_, err := s.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnFindPolygonsShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnFindPolygons = e.ErrInternal
	s.AnnotationRepo = &annotationRepo
	_, err := s.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestErrOnImageExistsInCollectionShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.ImageRepo = &fk.ImageRepo{ErrOnImageExistsInCollection: e.ErrInternal}
	_, err := s.Find(im.NewImageId(), "a-collection")
	assert.NotNil(t, err)
}

func TestFindImageGivesCorrectAnnotations(t *testing.T) {
	s, collection, image, _ := Setup()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	imageLabel := a.NewImageLabel(label)
	annotationRepo := fk.NewAnnotationRepo()
	s.AnnotationRepo = &annotationRepo
	err := annotationRepo.AddImageLabel(image.Id, collection.Name, imageLabel)
	r, err := s.Find(image.Id, collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, collection.Name, r.Collection.Name)
	assert.Equal(t, 1, len(r.Labels))
}

func TestImageReaderGivesCorrectBytes(t *testing.T) {
	s, _, image, data := Setup()
	r, err := s.Find(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	reader, err := r.Open()
	assert.NoError(t, err)
	defer reader.Close()

	gotBytes, _ := io.ReadAll(reader)
	assert.Equal(t, true, bytes.Equal(gotBytes, data))
}

func TestFindDoesNotFetchRawData(t *testing.T) {
	s, _, image, _ := Setup()
	fileStore := s.FileStore.(*fk.FileStore)

	r, err := s.Find(image.Id, image.Collection.Name)
	assert.NoError(t, err)
	assert.Equal(t, 0, fileStore.NumGets)

	reader, err := r.Open()
	assert.NoError(t, err)
	defer reader.Close()
	assert.Equal(t, 1, fileStore.NumGets)
}

func TestOpenImageWithoutSourceGivesError(t *testing.T) {
	image := im.Image{Id: im.NewImageId()}
	_, err := image.Open()
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestHandleErrorOnOpen(t *testing.T) {
	s, _, image, _ := Setup()
	s.FileStore = &fk.FileStore{ErrOnGet: e.ErrNotFound}

	r, err := s.Find(image.Id, image.Collection.Name)
	assert.NoError(t, err)

	_, err = r.Open()
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestRetrieveSpecs(t *testing.T) {
	s, _, image, _ := Setup()
	r, _ := s.Find(image.Id, image.Collection.Name)
	assert.Equal(t, image.Specs, r.Specs)
}

func TestRetrieveMetaData(t *testing.T) {
	s, collection, image, _ := Setup()
	r, _ := s.Find(image.Id, collection.Name)
	assert.Equal(t, image.Meta, r.Meta)
}

func TestShallowCopyOneImage(t *testing.T) {
	store, _, image, dstCollection, imrepo, _ := SetupCopy()
	err := store.ShallowCopy(image.Id, dstCollection.Name)
	assert.NoError(t, err)
	exists, err := imrepo.ImageExistsInCollection(image.Id, dstCollection.Name)
	assert.NoError(t, err)
	assert.True(t, exists)
}

func TestDeepCopyOneImage(t *testing.T) {
	store, srcCollection, image, dstCollection, _, _ := SetupCopy()
	err := store.DeepCopy(srcCollection.Name, image.Id, dstCollection.Name)
	assert.NoError(t, err)
	r, err := store.Find(image.Id, dstCollection.Name)
	assert.NoError(t, err)
	assert.NotZero(t, r.NumAnnotations())
}

func TestDeepCopyKeepsAuthorAndTimeWithNewId(t *testing.T) {
	store, srcCollection, image, dstCollection, _, _ := SetupCopy()
	err := store.DeepCopy(srcCollection.Name, image.Id, dstCollection.Name)
	r, err := store.Find(image.Id, dstCollection.Name)
	assert.NoError(t, err)
	assert.Equal(t, image.Labels[0].Author, r.Labels[0].Author)
	assert.Equal(t, image.Labels[0].Time, r.Labels[0].Time)
}

func TestPaginateNonExistingCollectionShouldFail(t *testing.T) {
	store, _, _, _ := Setup()
	_, _, err := store.PaginateCollection(
		"non-existing-collection",
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Error(t, err)
}

func TestPaginateCollection(t *testing.T) {
	store, collection, _, _ := Setup()
	images, _, _ := store.PaginateCollection(
		collection.Name,
		pag.PaginationParams{Page: 1, PageSize: 1},
	)
	assert.Equal(t, 1, len(images))
}

func TestExistsOnMissingFileShouldReturnFalse(t *testing.T) {
	store, _, _, _ := Setup()
	store.FileStore = &fk.FileStore{Missing: true}
	id := im.NewImageId()
	store.ImageRepo = &fk.ImageRepo{ImagesInfo: []im.ImageInfo{
		{Id: id, Specs: im.Specs{MIMEType: "image/jpeg"}},
	}}
	exists, err := store.Exists(id)
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestExistsOnFileStoreErrorShouldFail(t *testing.T) {
	store, _, _, _ := Setup()
	store.FileStore = &fk.FileStore{ErrOnExists: e.ErrInternal}
	id := im.NewImageId()
	store.ImageRepo = &fk.ImageRepo{ImagesInfo: []im.ImageInfo{
		{Id: id, Specs: im.Specs{MIMEType: "image/jpeg"}},
	}}
	_, err := store.Exists(id)
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestExistsOnExistingFileShouldReturnTrue(t *testing.T) {
	store, _, _, _ := Setup()
	store.FileStore = &fk.FileStore{}
	id := im.NewImageId()
	store.ImageRepo = &fk.ImageRepo{ImagesInfo: []im.ImageInfo{
		{Id: id, Specs: im.Specs{MIMEType: "image/jpeg"}},
	}}
	exists, err := store.Exists(id)
	assert.NoError(t, err)
	assert.True(t, *exists)
}
