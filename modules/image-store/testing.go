package image_store

import (
	"bytes"
	"crypto/sha256"
	"time"

	"github.com/jonboulle/clockwork"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	fk "github.com/lejeunel/vignette/fakes"

	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
)

type TestingTransactor struct {
	*Repos
}

func (m *TestingTransactor) RunInTx(
	fn func(Repos) error,
) error {
	return fn(*m.Repos)
}

type TestStore struct {
	ImageStore
	*fk.ImageRepo
	*fk.CollectionRepo
	*fk.LabelRepo
	*fk.AnnotationRepo
	*fk.FileStore
	*fk.MetaDataRepo
	*fk.SpecsDetector
	*clockwork.FakeClock
}

type Testing struct {
	TestStore
	Specs                 im.Specs
	ImageInSource         im.Image
	ImageInDestination    im.Image
	SourceCollection      clc.Collection
	DestinationCollection clc.Collection
	lbl.Label
	ImageInSourceData      []byte
	ImageInDestinationData []byte
}

func SetupTestStore() TestStore {
	clRepo := fk.CollectionRepo{}
	imRepo := fk.NewImageRepo()
	anRepo := fk.NewAnnotationRepo()
	metaRepo := fk.NewMetaDataRepo()
	lblRepo := fk.LabelRepo{}
	fileStore := fk.FileStore{}
	specsDetect := fk.SpecsDetector{Return: im.Specs{MIMEType: "image/jpeg"}}
	hasherFn := sha256.New
	now := time.Now()
	clock := clockwork.NewFakeClockAt(now)
	repos := Repos{&imRepo, &clRepo, &anRepo, &metaRepo, &lblRepo}
	tx := TestingTransactor{&repos}
	store := New(
		repos,
		&tx,
		&fileStore,
		WithSpecsDetector(&specsDetect),
		WithClock(clock),
		WithHasher(hasherFn),
	)
	return TestStore{
		store,
		&imRepo,
		&clRepo,
		&lblRepo,
		&anRepo,
		&fileStore,
		&metaRepo,
		&specsDetect,
		clock,
	}
}

func Setup() Testing {
	ts := SetupTestStore()
	specs := im.Specs{MIMEType: "image/jpeg"}

	label := lbl.NewLabel(lbl.NewLabelId(), "a-label")
	ts.LabelRepo.Create(label)

	src := clc.NewCollection(clc.NewCollectionId(), "source-collection")
	dst := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	ts.CollectionRepo.Create(src)
	ts.CollectionRepo.Create(dst)

	imageInSource := im.NewImage(im.NewImageId(), src)
	imageInSource.Specs = specs
	imageInSource.Meta = []m.MetaData{{Key: "first-key", Value: 123}}
	sourceImageData := []byte("source-image-data")

	hasher := ts.NewHasher()
	hasher.Write(sourceImageData)

	ts.ImageRepo.AddImage(imageInSource.Id, hasher.Sum(nil), imageInSource.Specs)
	ts.ImageRepo.AddToCollection(imageInSource.Id, src.Name)
	ts.FileStore.Store(imageInSource.Filename(), bytes.NewBuffer(sourceImageData))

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

	imageInDestination := im.NewImage(im.NewImageId(), src)
	imageInDestination.Specs = im.Specs{MIMEType: "image/jpeg"}
	imageInDestination.Meta = []m.MetaData{{Key: "first-key", Value: 123}}
	destinationImageData := []byte("destination-image-data")
	ts.ImageRepo.AddImage(imageInDestination.Id, destinationImageData, imageInDestination.Specs)
	ts.ImageRepo.AddToCollection(imageInDestination.Id, src.Name)
	ts.FileStore.Store(imageInDestination.Filename(), bytes.NewBuffer(destinationImageData))

	return Testing{
		ts,
		specs, imageInSource, imageInDestination, src, dst, label, sourceImageData,
		destinationImageData,
	}
}
