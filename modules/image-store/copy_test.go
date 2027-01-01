package image_store

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	st "github.com/lejeunel/vignette/shared/testing"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
)

type TestingCopy struct {
	TestStore
	ImageInSource         im.Image
	ImageInDestination    im.Image
	SourceCollection      clc.Collection
	DestinationCollection clc.Collection
	lbl.Label
	ImageInSourceData      []byte
	ImageInDestinationData []byte
}

func SetupCopy() TestingCopy {
	ts := SetupTestStore()

	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	ts.LabelRepo.Create(label)

	src := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	dst := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	ts.CollectionRepo.Create(src)
	ts.CollectionRepo.Create(dst)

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

	imageInDestination := im.NewImage(im.NewImageId(), src, im.WithType(im.JPEG))
	imageInDestination.AddMeta("first-key", 123)
	destinationImageData := st.TestPNGImage
	ts.ImageRepo.AddImage(imageInDestination.Id, destinationImageData, imageInDestination.Specs)
	ts.ImageRepo.AddToCollection(imageInDestination.Id, src.Name)
	fname, _ = imageInDestination.Filename()
	ts.FileStore.Store(*fname, bytes.NewBuffer(destinationImageData))

	return TestingCopy{
		ts,
		imageInSource, imageInDestination, src, dst, label, sourceImageData,
		destinationImageData,
	}
}

func TestShallowCopyOneImage(t *testing.T) {
	s := SetupCopy()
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
	s := SetupCopy()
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
	s := SetupCopy()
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
