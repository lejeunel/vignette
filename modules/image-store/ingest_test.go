package image_store

import (
	"bytes"
	"hash"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestIngestNonExistingCollectionShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	repos.CollectionRepo = &fk.CollectionRepo{ErrOnFind: e.ErrNotFound}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{})
	assert.Error(t, err)
}

func TestHandleArtefactRepoError(t *testing.T) {
	repos := NewTestingRepos()
	repos.CollectionRepo = &fk.CollectionRepo{ErrOnFind: e.ErrInternal}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{})
	assert.Error(t, err)
}

func TestNonExistingLabelShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	repos.LabelRepo = &fk.LabelRepo{ErrOnFind: e.ErrNotFound}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{Labels: []string{"a-label"}})
	assert.Error(t, err)
}

func TestHandleLabelExistsInternalErr(t *testing.T) {
	repos := NewTestingRepos()
	repos.LabelRepo = &fk.LabelRepo{ErrOnFind: e.ErrInternal}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{Labels: []string{"a-label"}})
	assert.Error(t, err)
}

func TestHandleIngestionInternalErr(t *testing.T) {
	repos := NewTestingRepos()
	imRepo := fk.NewImageRepo()
	imRepo.ErrOnAddToCollection = e.ErrInternal
	repos.ImageRepo = &imRepo
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{Reader: &fk.ImageReader{}})
	assert.Error(t, err)
}

func TestHandleAddLabelInternalErr(t *testing.T) {
	repos := NewTestingRepos()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnAddLabel = e.ErrInternal
	repos.AnnotationRepo = &annotationRepo
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{Labels: []string{"a-label"}, Reader: &fk.ImageReader{}})
	assert.Error(t, err)
}

func TestAddImageDuplicateHashShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	existingHash := []byte("the-hash")
	imRepo := fk.NewImageRepo()
	imRepo.AddImage(im.NewImageId(), existingHash, im.Specs{})
	repos.ImageRepo = &imRepo
	ing := newTestingIngestStore(repos)
	ing.NewHasher = func() hash.Hash { return &fk.Hasher{Sum_: existingHash} }
	_, err := ing.Ingest(IngestRequest{Reader: &fk.ImageReader{}, Collection: collection.Name})
	assert.ErrorIs(t, err, e.ErrDuplicate)
}

func TestHandleDuplicateHashInternalErr(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	imRepo := fk.NewImageRepo()
	imRepo.ErrOnFindHash = e.ErrInternal
	repos.ImageRepo = &imRepo
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{Collection: collection.Name, Reader: &fk.ImageReader{}})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestNonExistingBBoxLabelShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	repos.LabelRepo = &fk.LabelRepo{ErrOnFind: e.ErrNotFound}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{
		BoundingBoxes: []a.BoundingBoxRequest{{Label: "a-label"}},
		Reader:        &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleBoundingBoxValidationError(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		BoundingBoxes: []a.BoundingBoxRequest{
			{Label: "a-label", Xc: 10, Yc: 10, Width: -2, Height: -4},
		},
		Reader: &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestHandleAddBoundingBoxInternalErr(t *testing.T) {
	repos := NewTestingRepos()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnAddBoundingBox = e.ErrInternal
	repos.AnnotationRepo = &annotationRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	_, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		BoundingBoxes: []a.BoundingBoxRequest{
			{Label: "a-label", Xc: 10, Yc: 10, Width: 2, Height: 4},
		},
		Reader: &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestInternalErrOnAddLabelMustDeleteImage(t *testing.T) {
	fileStore := &fk.FileStore{}
	repos := NewTestingRepos()
	annotationRepo := fk.NewAnnotationRepo()
	annotationRepo.ErrOnAddLabel = e.ErrInternal
	repos.AnnotationRepo = &annotationRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	ing.FileStore = fileStore
	ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Labels:     []string{"a-label"}, Reader: &fk.ImageReader{},
	})
	assert.Equal(t, 1, fileStore.NumDeletedItems)
}

func TestCorrectDataIsStored(t *testing.T) {
	repos := NewTestingRepos()
	artefactRepo := &fk.FileStore{}
	ing := newTestingIngestStore(repos)
	ing.FileStore = artefactRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	ing.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}

	data := []byte("the-data")
	ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Reader:     &fk.ImageReader{Buffer: *bytes.NewBuffer(data)},
	})
	assert.True(t, bytes.Equal(artefactRepo.GotData, data))
}

func TestAddBoundingBoxToImage(t *testing.T) {
	repos := NewTestingRepos()
	anRepo := fk.NewAnnotationRepo()
	repos.AnnotationRepo = &anRepo
	ing := newTestingIngestStore(repos)
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	ing.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}

	r, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		BoundingBoxes: []a.BoundingBoxRequest{
			{Label: "a-label", Xc: 10, Yc: 10, Width: 2, Height: 4},
		},
		Reader: &fk.ImageReader{},
	})
	assert.NoError(t, err)
	boxes, err := anRepo.FindBoundingBoxes(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(boxes))
}

func TestAddPolygon(t *testing.T) {
	repos := NewTestingRepos()
	anRepo := fk.NewAnnotationRepo()
	repos.AnnotationRepo = &anRepo
	ing := newTestingIngestStore(repos)
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	ing.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}

	r, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Polygons: []a.PolygonRequest{
			{
				Label:  "a-label",
				Points: a.Points{Coordinates: [][2]float32{{0, 0}, {0, 1}, {1, 1}}},
			},
		},
		Reader: &fk.ImageReader{},
	})
	assert.NoError(t, err)

	polys, err := anRepo.FindPolygons(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(polys))
}

func TestInternalErrOnAddImageShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	imRepo := fk.NewImageRepo()
	imRepo.ErrOnAddImage = e.ErrInternal
	repos.ImageRepo = &imRepo
	ing := newTestingIngestStore(repos)
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	ing.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}

	_, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Labels:     []string{"a-label"}, Reader: &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestAddRawImage(t *testing.T) {
	repos := NewTestingRepos()
	imageRepo := fk.NewImageRepo()
	repos.ImageRepo = &imageRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}

	ing := newTestingIngestStore(repos)
	wantHash := []byte("the-hash")
	ing.NewHasher = func() hash.Hash { return &fk.Hasher{Sum_: wantHash} }
	r, _ := ing.Ingest(IngestRequest{Collection: collection.Name, Reader: &fk.ImageReader{}})
	info, err := imageRepo.GetInfo(r.ImageId)
	assert.NoError(t, err)
	assert.True(t, bytes.Equal(wantHash, info.Hash))
}

func TestAddImageLabel(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	resp, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Labels:     []string{"a-label"},
		Reader:     &fk.ImageReader{},
	})
	lbls, err := repos.AnnotationRepo.FindImageLabels(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(lbls))
}

func TestIngestStampsAnnotationsWithUserAndTime(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	ing := newTestingIngestStore(repos, WithClock(clockwork.NewFakeClockAt(now)))
	resp, _ := ing.Ingest(IngestRequest{
		UserId:     "the-user",
		Collection: collection.Name,
		Labels:     []string{"a-label"},
		Reader:     &fk.ImageReader{},
	})
	lbls, err := repos.AnnotationRepo.FindImageLabels(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, "the-user", *lbls[0].Author)
	assert.True(t, now.Equal(*lbls[0].Time))
}

func TestValidationErrOnImageMIMETypeInferShouldFail(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	ing.SpecsDetector = &fk.SpecsDetector{Err: e.ErrValidation}
	_, err := ing.Ingest(IngestRequest{Collection: collection.Name, Reader: &fk.ImageReader{}})
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestShouldAddMIMEType(t *testing.T) {
	repos := NewTestingRepos()
	imageRepo := fk.NewImageRepo()
	repos.ImageRepo = &imageRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	specs := im.Specs{MIMEType: "image/jpeg"}
	ing.SpecsDetector = &fk.SpecsDetector{Return: specs}
	r, err := ing.Ingest(IngestRequest{Collection: collection.Name, Reader: &fk.ImageReader{}})
	assert.NoError(t, err)
	info, err := imageRepo.GetInfo(r.ImageId)
	assert.NoError(t, err)
	assert.Equal(t, specs.MIMEType, info.MIMEType)
}

func TestCollectionWithoutGroup(t *testing.T) {
	repos := NewTestingRepos()
	ing := newTestingIngestStore(repos)
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	ing.CollectionRepo = &fk.CollectionRepo{
		Collections: []clc.Collection{collection},
	}
	_, err := ing.Ingest(IngestRequest{Reader: &fk.ImageReader{}, Collection: collection.Name})
	assert.NoError(t, err)
}

func TestShouldStoreIngestionTime(t *testing.T) {
	repos := NewTestingRepos()
	imRepo := fk.NewImageRepo()
	repos.ImageRepo = &imRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	specs := im.Specs{MIMEType: "image/jpeg"}
	now := time.Now()
	ing.Clock = clockwork.NewFakeClockAt(now)
	ing.SpecsDetector = &fk.SpecsDetector{Return: specs}
	r, err := ing.Ingest(IngestRequest{Collection: collection.Name, Reader: &fk.ImageReader{}})
	assert.NoError(t, err)
	info, err := imRepo.GetInfo(r.ImageId)
	assert.NoError(t, err)
	assert.Equal(t, now, info.IngestedAt)
}

func TestHandleInvalidSpecsError(t *testing.T) {
	repos := NewTestingRepos()
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)
	ing.SpecsDetector = &fk.SpecsDetector{Err: e.ErrValidation}
	_, err := ing.Ingest(IngestRequest{Collection: collection.Name})
	assert.Error(t, err)
}

func TestAddMetadata(t *testing.T) {
	repos := NewTestingRepos()
	metaRepo := fk.NewMetaDataRepo()
	repos.MetaRepo = &metaRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	ing := newTestingIngestStore(repos)

	res, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     &fk.ImageReader{},
	})
	assert.NoError(t, err)
	got, err := metaRepo.GetValue(collection.Name, res.ImageId, "a-key")
	assert.NoError(t, err)
	assert.Equal(t, "a-value", *got)
}

func TestInvalidMetadataShouldFailBeforeStoringImage(t *testing.T) {
	tests := []struct {
		name string
		opt  Option
	}{
		{"invalid key", WithKeyValidator(&fk.StringValidator{Invalid: true})},
		{"invalid value", WithValueValidator(&fk.ValueValidator{Invalid: true})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repos := NewTestingRepos()
			metaRepo := fk.NewMetaDataRepo()
			repos.MetaRepo = &metaRepo
			collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
			repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
			fileStore := &fk.FileStore{}
			ing := newTestingIngestStore(repos, tt.opt)
			ing.FileStore = fileStore

			_, err := ing.Ingest(IngestRequest{
				Collection: collection.Name,
				Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
				Reader:     &fk.ImageReader{Buffer: *bytes.NewBufferString("the-data")},
			})
			assert.ErrorIs(t, err, e.ErrValidation)
			assert.Nil(t, fileStore.GotData)
			assert.Empty(t, metaRepo.Meta)
		})
	}
}

func TestInternalErrOnAddMetadataMustDeleteImage(t *testing.T) {
	repos := NewTestingRepos()
	metaRepo := fk.NewMetaDataRepo()
	metaRepo.ErrOnAdd = e.ErrInternal
	repos.MetaRepo = &metaRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	fileStore := &fk.FileStore{}
	ing := newTestingIngestStore(repos)
	ing.FileStore = fileStore

	_, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
	assert.Equal(t, 1, fileStore.NumDeletedItems)
}

func TestInvalidPolygonShouldFailBeforeStoringImage(t *testing.T) {
	repos := NewTestingRepos()
	anRepo := fk.NewAnnotationRepo()
	repos.AnnotationRepo = &anRepo
	collection := clc.NewCollection(clc.NewCollectionId(), "a-collection")
	repos.CollectionRepo = &fk.CollectionRepo{Collections: []clc.Collection{collection}}
	fileStore := &fk.FileStore{}
	ing := newTestingIngestStore(repos)
	ing.FileStore = fileStore

	_, err := ing.Ingest(IngestRequest{
		Collection: collection.Name,
		Polygons: []a.PolygonRequest{
			{Label: "a-label", Points: a.Points{Coordinates: [][2]float32{{0, 0}, {1, 1}}}},
		},
		Reader: &fk.ImageReader{Buffer: *bytes.NewBufferString("the-data")},
	})
	assert.ErrorIs(t, err, e.ErrValidation)
	assert.Nil(t, fileStore.GotData)
}
