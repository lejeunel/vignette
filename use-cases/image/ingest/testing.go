package ingest

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	ing "github.com/lejeunel/vignette/modules/image-store"
	t "github.com/lejeunel/vignette/shared/testing"
)

// TestingIngester records the request it receives.
type TestingIngester struct {
	Got *ing.IngestRequest
}

func (i *TestingIngester) Ingest(r ing.IngestRequest) (*ing.IngestResponse, error) {
	i.Got = &r
	return &ing.IngestResponse{Collection: r.Collection}, nil
}

func NewTestingIngester() *TestingIngester {
	return &TestingIngester{}
}

func NewTestingInteractor(repo CollectionRepo, opts ...Option) *Interactor {
	i := &Interactor{
		Ingester:       NewTestingIngester(),
		Auth:           auth.NewVoidAuth(),
		CollectionRepo: repo,
	}
	for _, opt := range opts {
		opt(i)
	}
	return i
}

type FakePresenter struct {
	Got        *ing.IngestResponse
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessIngestImage(r ing.IngestResponse) {
	p.Got = &r
	p.GotSuccess = true
}
