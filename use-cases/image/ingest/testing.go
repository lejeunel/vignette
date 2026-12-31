package ingest

import (
	ing "github.com/lejeunel/vignette/modules/image-store"
	t "github.com/lejeunel/vignette/shared/testing"
)

type FakePresenter struct {
	Got        *ing.IngestResponse
	GotSuccess bool
	t.TestingErrPresenter
}

func (p *FakePresenter) SuccessIngestImage(r ing.IngestResponse) {
	p.Got = &r
	p.GotSuccess = true
}
