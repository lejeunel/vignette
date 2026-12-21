package ingest

import (
	ing "github.com/lejeunel/vignette/modules/image-store"
)

type OutputPort interface {
	SuccessIngestImage(ing.IngestResponse)
	Error(error)
}
