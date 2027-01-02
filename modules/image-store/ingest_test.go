package image_store

import (
	"bytes"
	"io"
	"testing"
	"time"

	an "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	st "github.com/lejeunel/vignette/shared/testing"
	"github.com/stretchr/testify/assert"
)

type TestingIngest struct {
	TestStore
	im.Image
	clc.Collection
	lbl.Label
	Data []byte
	io.Reader
}

func SetupIngest() TestingIngest {
	ts := SetupTestStore()

	label := lbl.NewLabel("a-label")
	ts.LabelRepo.Create(label)

	collection := clc.NewCollection("source-collection")
	ts.CollectionRepo.Create(collection)

	image := im.NewImage(collection, im.WithType(im.JPEG))
	image.AddMeta("first-key", 123)
	imageData := st.TestJPGImage

	hasher := ts.NewHasher()
	hasher.Write(imageData)

	imageLabel := an.NewImageLabel(label)
	user := "user@example.com"
	now := time.Now()
	imageLabel.Author = &user
	imageLabel.Time = &now
	image.AddLabel(imageLabel)
	ts.AnnotationRepo.AddImageLabel(image.Id, collection.Name, image.Labels[0])

	for _, md := range image.Meta {
		ts.MetaDataRepo.Set(collection.Name, image.Id, md.Key, md.Value)
	}
	return TestingIngest{
		ts,
		image, collection, label, imageData,
		bytes.NewBuffer(imageData),
	}
}

func TestIngestImageToNonExistingCollectionShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{Collection: "non-existing-collection"})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestNonExistingLabelShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{Labels: []string{"non-existing-label"}})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleAddLabelInternalErr(t *testing.T) {
	s := SetupIngest()
	s.AnnotationRepo.ErrOnAddLabel = e.ErrInternal
	_, err := s.ImageStore.Ingest(
		IngestRequest{Labels: []string{"a-label"}, Reader: s.Reader},
	)
	assert.Error(t, err)
}

func TestAddImageWithDuplicateHashShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Reader:     s.Reader,
	})
	assert.NoError(t, err)
	_, err = s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Reader:     bytes.NewBuffer(s.Data),
	})
	assert.ErrorIs(t, err, e.ErrDuplicate)
}

func TestNonExistingBBoxLabelShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{
		BoundingBoxes: []b.BoundingBoxRequest{{Label: "non-existing-label"}},
		Reader:        s.Reader,
	})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleBoundingBoxValidationError(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		BoundingBoxes: []b.BoundingBoxRequest{
			{Label: s.Label.Name, Xc: 10, Yc: 10, Width: -2, Height: -4},
		},
		Reader: s.Reader,
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestCorrectDataIsStored(t *testing.T) {
	s := SetupIngest()
	s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Reader:     s.Reader,
	})
	assert.True(t, bytes.Equal(s.FileStore.GotData, s.Data))
}

func TestAddBoundingBoxToImage(t *testing.T) {
	s := SetupIngest()
	r, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		BoundingBoxes: []b.BoundingBoxRequest{
			{Label: s.Label.Name, Xc: 10, Yc: 10, Width: 2, Height: 4},
		},
		Reader: s.Reader,
	})
	assert.NoError(t, err)
	boxes, err := s.Repos.AnnotationRepo.FindBoundingBoxes(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(boxes))
}

func TestAddPolygon(t *testing.T) {
	s := SetupIngest()
	r, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Polygons: []p.PolygonRequest{
			{
				Label:  s.Label.Name,
				Points: p.Points{Coordinates: [][2]float32{{0, 0}, {0, 1}, {1, 1}}},
			},
		},
		Reader: s.Reader,
	})
	assert.NoError(t, err)

	polys, err := s.Repos.AnnotationRepo.FindPolygons(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(polys))
}

func TestInternalErrOnAddImageShouldFail(t *testing.T) {
	s := SetupIngest()
	s.ImageRepo.ErrOnAddImage = e.ErrInternal
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Labels:     []string{s.Label.Name}, Reader: s.Reader,
	})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestAddRawImage(t *testing.T) {
	s := SetupIngest()
	ri, _ := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Reader:     s.Reader,
	})
	rf, _ := s.ImageStore.Find(ri.ImageId, ri.Collection)
	fname, _ := rf.Filename()
	reader, _ := s.FileStore.Get(*fname)
	rb, _ := io.ReadAll(reader)
	assert.True(t, bytes.Equal(s.Data, rb))
}

func TestAddImageLabel(t *testing.T) {
	s := SetupIngest()
	resp, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Labels:     []string{s.Label.Name},
		Reader:     s.Reader,
	})
	image, err := s.ImageStore.Find(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(image.Labels))
}

func TestIngestStampsAnnotationsWithUserAndTime(t *testing.T) {
	s := SetupIngest()
	author := "the-author"
	resp, _ := s.ImageStore.Ingest(IngestRequest{
		UserId:     author,
		Collection: s.Collection.Name,
		Labels:     []string{s.Label.Name},
		Reader:     s.Reader,
	})
	r, err := s.ImageStore.Find(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, author, *r.Labels[0].Author)
	assert.True(t, s.Clock.Now().Equal(*r.Labels[0].Time))
}

func TestValidationErrOnImageMIMETypeInferShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(
		IngestRequest{Collection: s.Collection.Name, Reader: bytes.NewBuffer([]byte{})},
	)
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestShouldAddSpecs(t *testing.T) {
	s := SetupIngest()
	r, err := s.ImageStore.Ingest(
		IngestRequest{Collection: s.Collection.Name, Reader: bytes.NewBuffer(s.Data)},
	)
	assert.NoError(t, err)
	info, err := s.ImageRepo.GetInfo(r.ImageId)
	assert.NoError(t, err)
	wantSpecs, _, _ := s.SpecsDetector.Detect(bytes.NewBuffer(s.Data))
	assert.Equal(t, wantSpecs.MIMEType, info.Specs.MIMEType)
}

func TestHandleInvalidSpecsError(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Reader:     bytes.NewBuffer([]byte{}),
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestAddMetadata(t *testing.T) {
	s := SetupIngest()
	res, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     s.Reader,
	})
	assert.NoError(t, err)
	got, err := s.MetaDataRepo.GetValue(s.Collection.Name, res.ImageId, "a-key")
	assert.NoError(t, err)
	assert.Equal(t, "a-value", *got)
}

func TestInvalidMetadataShouldFail(t *testing.T) {
	tests := []struct {
		name         string
		invalidKey   bool
		invalidValue bool
	}{
		{"invalid key", true, false},
		{"invalid value", false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := SetupIngest()
			s.ImageStore.KeyValidator = &fk.StringValidator{Invalid: tt.invalidKey}
			s.ImageStore.ValueValidator = &fk.ValueValidator{Invalid: tt.invalidValue}
			_, err := s.ImageStore.Ingest(IngestRequest{
				Collection: s.Collection.Name,
				Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
				Reader:     s.Reader,
			})
			assert.ErrorIs(t, err, e.ErrValidation)
		})
	}
}

func TestInternalErrOnAddMetadataMustDeleteImage(t *testing.T) {
	s := SetupIngest()
	s.MetaDataRepo.ErrOnAdd = e.ErrInternal
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     s.Reader,
	})
	assert.ErrorIs(t, err, e.ErrInternal)
	assert.Equal(t, 1, s.FileStore.NumDeletedItems)
}

func TestInvalidPolygonShouldFail(t *testing.T) {
	s := SetupIngest()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.Collection.Name,
		Polygons: []p.PolygonRequest{
			{Label: s.Label.Name, Points: p.Points{Coordinates: [][2]float32{{0, 0}, {1, 1}}}},
		},
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}
