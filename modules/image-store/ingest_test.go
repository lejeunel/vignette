package image_store

import (
	"bytes"
	"io"
	"testing"

	a "github.com/lejeunel/vignette/entities/annotation"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestIngestImageToNonExistingCollectionShouldFail(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{Collection: "non-existing-collection"})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestNonExistingLabelShouldFail(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{Labels: []string{"non-existing-label"}})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleIngestionInternalErr(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Reader:     &fk.ImageReader{Err: e.ErrInternal},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestHandleAddLabelInternalErr(t *testing.T) {
	s := Setup()
	s.AnnotationRepo.ErrOnAddLabel = e.ErrInternal
	_, err := s.ImageStore.Ingest(
		IngestRequest{Labels: []string{"a-label"}, Reader: &fk.ImageReader{}},
	)
	assert.Error(t, err)
}

func TestAddImageWithDuplicateHashShouldFail(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Reader:     bytes.NewBuffer(s.ImageInSourceData),
	})
	assert.ErrorIs(t, err, e.ErrDuplicate)
}

func TestNonExistingBBoxLabelShouldFail(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{
		BoundingBoxes: []a.BoundingBoxRequest{{Label: "non-existing-label"}},
		Reader:        &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleBoundingBoxValidationError(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		BoundingBoxes: []a.BoundingBoxRequest{
			{Label: s.Label.Name, Xc: 10, Yc: 10, Width: -2, Height: -4},
		},
		Reader: &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestCorrectDataIsStored(t *testing.T) {
	s := Setup()
	data := []byte("the-data")
	s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Reader:     &fk.ImageReader{Buffer: *bytes.NewBuffer(data)},
	})
	assert.True(t, bytes.Equal(s.FileStore.GotData, data))
}

func TestAddBoundingBoxToImage(t *testing.T) {
	s := Setup()
	r, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		BoundingBoxes: []a.BoundingBoxRequest{
			{Label: s.Label.Name, Xc: 10, Yc: 10, Width: 2, Height: 4},
		},
		Reader: &fk.ImageReader{},
	})
	assert.NoError(t, err)
	boxes, err := s.Repos.AnnotationRepo.FindBoundingBoxes(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(boxes))
}

func TestAddPolygon(t *testing.T) {
	s := Setup()
	r, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Polygons: []a.PolygonRequest{
			{
				Label:  s.Label.Name,
				Points: a.Points{Coordinates: [][2]float32{{0, 0}, {0, 1}, {1, 1}}},
			},
		},
		Reader: &fk.ImageReader{},
	})
	assert.NoError(t, err)

	polys, err := s.Repos.AnnotationRepo.FindPolygons(r.ImageId, r.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(polys))
}

func TestInternalErrOnAddImageShouldFail(t *testing.T) {
	s := Setup()
	s.ImageRepo.ErrOnAddImage = e.ErrInternal
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Labels:     []string{s.Label.Name}, Reader: &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
}

func TestAddRawImage(t *testing.T) {
	s := Setup()
	data := []byte("the-hash")
	ri, _ := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Reader:     &fk.ImageReader{Buffer: *bytes.NewBuffer(data)},
	})
	rf, _ := s.ImageStore.Find(ri.ImageId, ri.Collection)
	fname, _ := rf.Filename()
	reader, _ := s.FileStore.Get(*fname)
	rb, _ := io.ReadAll(reader)
	assert.True(t, bytes.Equal(data, rb))
}

func TestAddImageLabel(t *testing.T) {
	s := Setup()
	resp, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Labels:     []string{s.Label.Name},
		Reader:     &fk.ImageReader{},
	})
	image, err := s.ImageStore.Find(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(image.Labels))
}

func TestIngestStampsAnnotationsWithUserAndTime(t *testing.T) {
	s := Setup()
	author := "the-author"
	resp, _ := s.ImageStore.Ingest(IngestRequest{
		UserId:     author,
		Collection: s.DestinationCollection.Name,
		Labels:     []string{s.Label.Name},
		Reader:     &fk.ImageReader{},
	})
	r, err := s.ImageStore.Find(resp.ImageId, resp.Collection)
	assert.NoError(t, err)
	assert.Equal(t, author, *r.Labels[0].Author)
	assert.True(t, s.Clock.Now().Equal(*r.Labels[0].Time))
}

func TestValidationErrOnImageMIMETypeInferShouldFail(t *testing.T) {
	s := Setup()
	s.SpecsDetector.Err = e.ErrValidation
	_, err := s.ImageStore.Ingest(
		IngestRequest{Collection: s.DestinationCollection.Name, Reader: &fk.ImageReader{}},
	)
	assert.ErrorIs(t, err, e.ErrValidation)
}

func TestShouldAddMIMEType(t *testing.T) {
	s := Setup()
	specs := im.Specs{MIMEType: "image/jpeg"}
	s.SpecsDetector.Return = specs
	r, err := s.ImageStore.Ingest(
		IngestRequest{Collection: s.DestinationCollection.Name, Reader: &fk.ImageReader{}},
	)
	assert.NoError(t, err)
	info, err := s.ImageRepo.GetInfo(r.ImageId)
	assert.NoError(t, err)
	assert.Equal(t, specs.MIMEType, info.MIMEType)
}

func TestHandleInvalidSpecsError(t *testing.T) {
	s := Setup()
	s.SpecsDetector.Err = e.ErrValidation
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Reader:     &fk.ImageReader{},
	})
	assert.Error(t, err)
}

func TestAddMetadata(t *testing.T) {
	s := Setup()
	res, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     &fk.ImageReader{},
	})
	assert.NoError(t, err)
	got, err := s.MetaDataRepo.GetValue(s.DestinationCollection.Name, res.ImageId, "a-key")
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
			s := Setup()
			s.ImageStore.KeyValidator = &fk.StringValidator{Invalid: tt.invalidKey}
			s.ImageStore.ValueValidator = &fk.ValueValidator{Invalid: tt.invalidValue}
			_, err := s.ImageStore.Ingest(IngestRequest{
				Collection: s.DestinationCollection.Name,
				Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
				Reader:     &fk.ImageReader{},
			})
			assert.ErrorIs(t, err, e.ErrValidation)
		})
	}
}

func TestInternalErrOnAddMetadataMustDeleteImage(t *testing.T) {
	s := Setup()
	s.MetaDataRepo.ErrOnAdd = e.ErrInternal
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Meta:       []m.MetaData{{Key: "a-key", Value: "a-value"}},
		Reader:     &fk.ImageReader{},
	})
	assert.ErrorIs(t, err, e.ErrInternal)
	assert.Equal(t, 1, s.FileStore.NumDeletedItems)
}

func TestInvalidPolygonShouldFail(t *testing.T) {
	s := Setup()
	_, err := s.ImageStore.Ingest(IngestRequest{
		Collection: s.DestinationCollection.Name,
		Polygons: []a.PolygonRequest{
			{Label: s.Label.Name, Points: a.Points{Coordinates: [][2]float32{{0, 0}, {1, 1}}}},
		},
	})
	assert.ErrorIs(t, err, e.ErrValidation)
}
