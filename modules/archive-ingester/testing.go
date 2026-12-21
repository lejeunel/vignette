package ingester

import (
	ii "github.com/lejeunel/vignette/modules/image-store"
)

type FakeImageIngester struct {
	Err    error
	Return ii.IngestResponse
}

func (i *FakeImageIngester) Ingest(r ii.IngestRequest) (*ii.IngestResponse, error) {
	if i.Err != nil {
		return nil, i.Err
	}
	return &i.Return, nil
}
