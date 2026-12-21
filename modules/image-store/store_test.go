package image_store

import (
	"bytes"
	"io"
	"testing"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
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
	return Repos{
		&fk.ImageRepo{
			ReturnSpecs: &image.Specs,
			Images: []im.BaseImage{
				{Id: image.Id, Collection: image.Collection.Name},
			},
		},
		&fk.CollectionRepo{
			Existing: []clc.Collection{image.Collection},
		},
		&fk.AnnotationRepo{},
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
	image.AddLabel(lbl.NewLabel(lbl.NewLabelId(), "a-label"))
	imrepo := fk.ImageRepo{
		Images:      []im.BaseImage{{Id: image.Id, Collection: srcCollection.Name}},
		ReturnSpecs: &im.Specs{MIMEType: "image/jpeg"},
	}
	anrepo := fk.AnnotationRepo{Labels: image.Labels}
	repos := Repos{
		ImageRepo: &imrepo,
		CollectionRepo: &fk.CollectionRepo{
			Existing: []clc.Collection{srcCollection, dstCollection},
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
	_, err := s.Find(im.BaseImage{
		Id:         im.NewImageId(),
		Collection: "a-collection",
	})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestErrOnFindLabelShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.AnnotationRepo = &fk.AnnotationRepo{ErrOnFindImageLabels: e.ErrInternal}
	_, err := s.Find(im.BaseImage{
		Id:         im.NewImageId(),
		Collection: "a-collection",
	})
	assert.NotNil(t, err)
}

func TestErrOnFindBoundingBoxesShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.AnnotationRepo = &fk.AnnotationRepo{ErrOnFindBoundingBoxes: e.ErrInternal}
	_, err := s.Find(im.BaseImage{
		Id:         im.NewImageId(),
		Collection: "a-collection",
	})
	assert.NotNil(t, err)
}

func TestErrOnFindPolygonsShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.AnnotationRepo = &fk.AnnotationRepo{ErrOnFindPolygons: e.ErrInternal}
	_, err := s.Find(im.BaseImage{
		Id:         im.NewImageId(),
		Collection: "a-collection",
	})
	assert.NotNil(t, err)
}

func TestErrOnImageExistsInCollectionShouldFail(t *testing.T) {
	s, _, _, _ := Setup()
	s.ImageRepo = &fk.ImageRepo{ErrOnImageExistsInCollection: e.ErrInternal}
	_, err := s.Find(im.BaseImage{
		Id:         im.NewImageId(),
		Collection: "a-collection",
	})
	assert.NotNil(t, err)
}

func TestFindImageGivesCorrectAnnotations(t *testing.T) {
	s, collection, image, _ := Setup()
	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	labels := []a.ImageLabel{{Id: a.NewAnnotationId(), Label: label}}
	bboxes := []a.BoundingBox{{Id: a.NewAnnotationId(), Label: label}}
	polygons := []a.Polygon{{Id: a.NewAnnotationId(), Label: label}}
	s.AnnotationRepo = &fk.AnnotationRepo{
		Labels:        labels,
		BoundingBoxes: bboxes, Polygons: polygons,
	}
	s.FileStore = &fk.FileStore{Data: []byte("test-data")}

	r, err := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: collection.Name,
	})
	assert.NoError(t, err)
	assert.Equal(t, collection.Name, r.Collection.Name)
	assert.Equal(t, 1, len(r.Labels))
	assert.Equal(t, 1, len(r.BoundingBoxes))
	assert.Equal(t, 1, len(r.Polygons))
}

func TestImageReaderGivesCorrectBytes(t *testing.T) {
	s, _, image, data := Setup()
	r, _ := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: image.Collection.Name,
	})
	reader, err := r.Open()
	assert.NoError(t, err)
	defer reader.Close()

	gotBytes, _ := io.ReadAll(reader)
	assert.Equal(t, true, bytes.Equal(gotBytes, data))
}

func TestFindDoesNotFetchRawData(t *testing.T) {
	s, _, image, _ := Setup()
	fileStore := s.FileStore.(*fk.FileStore)

	r, err := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: image.Collection.Name,
	})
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

	r, err := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: image.Collection.Name,
	})
	assert.NoError(t, err)

	_, err = r.Open()
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestRetrieveSpecs(t *testing.T) {
	s, _, image, _ := Setup()
	r, _ := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: image.Collection.Name,
	})
	assert.Equal(t, image.Specs, r.Specs)
}

func TestRetrieveMetaData(t *testing.T) {
	s, collection, image, _ := Setup()
	r, _ := s.Find(im.BaseImage{
		Id:         image.Id,
		Collection: collection.Name,
	})
	assert.Equal(t, image.Meta, r.Meta)
}

func TestShallowCopyOneImage(t *testing.T) {
	store, _, image, dstCollection, imrepo, _ := SetupCopy()
	err := store.ShallowCopy(image.Id, dstCollection.Name)
	assert.NoError(t, err)
	assert.Equal(t, dstCollection.Name, *imrepo.AddedIntoCollection)
}

func TestDeepCopyOneImage(t *testing.T) {
	store, srcCollection, image, dstCollection, _, anrepo := SetupCopy()
	err := store.DeepCopy(srcCollection.Name, image.Id, dstCollection.Name)
	assert.NoError(t, err)
	assert.NotNil(t, anrepo.AddedAnnotationId)
}

func TestDeepCopyKeepsAuthorAndTimeWithNewId(t *testing.T) {
	store, srcCollection, image, dstCollection, _, anrepo := SetupCopy()
	author := "the-author"
	when := time.Date(2025, 6, 7, 8, 9, 10, 0, time.UTC)
	anrepo.Labels[0].Author = &author
	anrepo.Labels[0].Time = &when
	originalId := anrepo.Labels[0].Id

	err := store.DeepCopy(srcCollection.Name, image.Id, dstCollection.Name)
	assert.NoError(t, err)
	if assert.NotNil(t, anrepo.GotUserId) && assert.NotNil(t, anrepo.GotTime) {
		assert.Equal(t, author, *anrepo.GotUserId)
		assert.True(t, when.Equal(*anrepo.GotTime))
	}
	assert.Equal(t, dstCollection.Name, anrepo.AddedOnCollection)
	if assert.NotNil(t, anrepo.AddedAnnotationId) {
		assert.NotEqual(t, originalId, *anrepo.AddedAnnotationId)
	}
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
	store.ImageRepo = &fk.ImageRepo{ReturnSpecs: &im.Specs{MIMEType: "image/jpeg"}}
	exists, err := store.Exists(im.NewImageId())
	assert.NoError(t, err)
	assert.False(t, *exists)
}

func TestExistsOnFileStoreErrorShouldFail(t *testing.T) {
	store, _, _, _ := Setup()
	store.FileStore = &fk.FileStore{ErrOnExists: e.ErrInternal}
	store.ImageRepo = &fk.ImageRepo{ReturnSpecs: &im.Specs{MIMEType: "image/jpeg"}}
	_, err := store.Exists(im.NewImageId())
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestExistsOnExistingFileShouldReturnTrue(t *testing.T) {
	store, _, _, _ := Setup()
	store.FileStore = &fk.FileStore{}
	store.ImageRepo = &fk.ImageRepo{ReturnSpecs: &im.Specs{MIMEType: "image/jpeg"}}
	exists, err := store.Exists(im.NewImageId())
	assert.NoError(t, err)
	assert.True(t, *exists)
}
