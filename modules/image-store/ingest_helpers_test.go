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
	return Repos{
		ImageRepo:      &fk.ImageRepo{},
		CollectionRepo: &fk.CollectionRepo{},
		LabelRepo: &fk.LabelRepo{
			Existing: []lbl.Label{lbl.NewLabel(lbl.NewLabelId(), "a-label")},
		},
		AnnotationRepo: &annotationRepo,
		MetaRepo:       &fk.MetaDataRepo{},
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
