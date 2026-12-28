package image_store

import (
	"hash"

	"github.com/jonboulle/clockwork"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
)

func NewTestingRepos() Repos {
	annotationRepo := fk.NewAnnotationRepo()
	metaRepo := fk.NewMetaDataRepo()
	imRepo := fk.NewImageRepo()
	return Repos{
		ImageRepo:      &imRepo,
		CollectionRepo: &fk.CollectionRepo{},
		LabelRepo: &fk.LabelRepo{
			Labels: []lbl.Label{lbl.NewLabel(lbl.NewLabelId(), "a-label")},
		},
		AnnotationRepo: &annotationRepo,
		MetaRepo:       &metaRepo,
	}
}

// newTestingIngestStore returns an ImageStore set up for ingestion tests.
func newTestingIngestStore(repos Repos, opts ...Option) ImageStore {
	defaults := []Option{
		WithHasher(func() hash.Hash { return &fk.Hasher{} }),
		WithSpecsDetector(&fk.SpecsDetector{Return: im.Specs{MIMEType: "image/jpeg"}}),
		WithClock(clockwork.NewFakeClock()),
	}
	return New(repos, &TestingTransactor{repos}, &fk.FileStore{}, nil, nil,
		append(defaults, opts...)...)
}
