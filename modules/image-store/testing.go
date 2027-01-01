package image_store

import (
	"crypto/sha256"
	"time"

	"github.com/jonboulle/clockwork"
	fk "github.com/lejeunel/vignette/fakes"
	rea "github.com/lejeunel/vignette/modules/reader"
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
	*rea.ImageSpecsDetector
	*clockwork.FakeClock
}

func SetupTestStore() TestStore {
	clRepo := fk.CollectionRepo{}
	imRepo := fk.NewImageRepo()
	anRepo := fk.NewAnnotationRepo()
	metaRepo := fk.NewMetaDataRepo()
	lblRepo := fk.LabelRepo{}
	fileStore := fk.FileStore{}
	specsDetect := rea.NewTestingImageSpecsDetector()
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
