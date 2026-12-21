package ingester

import (
	"hash"

	"github.com/jonboulle/clockwork"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	fk "github.com/lejeunel/vignette/fakes"
	kv "github.com/lejeunel/vignette/modules/string-validator"
	vv "github.com/lejeunel/vignette/modules/value-validator"
)

type TestingTransactor struct {
	Repos
}

func (m *TestingTransactor) RunInTx(
	fn func(Repos) error,
) error {
	return fn(m.Repos)
}

func NewTestingRepos() Repos {
	return Repos{
		ImageRepo:      &fk.ImageRepo{},
		CollectionRepo: &fk.CollectionRepo{},
		LabelRepo: &fk.LabelRepo{
			Existing: []lbl.Label{lbl.NewLabel(lbl.NewLabelId(), "a-label")},
		},
		AnnotationRepo: &fk.AnnotationRepo{},
		MetaDataRepo:   &fk.MetaDataRepo{},
	}
}

func NewTestingImageIngester(repos Repos, opts ...Option) *ImageIngester {
	i := &ImageIngester{
		NewHasher:          func() hash.Hash { return &fk.Hasher{} },
		Repos:              repos,
		Transactor:         &TestingTransactor{repos},
		ArtefactRepo:       &fk.FileStore{},
		ImageSpecsDetector: &fk.SpecsDetector{Return: im.Specs{MIMEType: "image/jpeg"}},
		KeyValidator:       kv.NewNameValidator(),
		ValueValidator:     vv.BaseTypeValidator{},
		Clock:              clockwork.NewFakeClock(),
	}
	for _, opt := range opts {
		opt(i)
	}
	return i
}
