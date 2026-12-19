package ingest

import (
	ing "github.com/lejeunel/vignette/modules/image-ingester"
)

type OutputPort interface {
	SuccessIngestImage(ing.Response)
	Error(error)
}
