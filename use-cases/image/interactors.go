package image

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	cp "github.com/lejeunel/vignette/use-cases/image/copy"
	"github.com/lejeunel/vignette/use-cases/image/delete"
	"github.com/lejeunel/vignette/use-cases/image/find"
	"github.com/lejeunel/vignette/use-cases/image/ingest"
	aig "github.com/lejeunel/vignette/use-cases/image/ingest-archive"
	"github.com/lejeunel/vignette/use-cases/image/list"
	"github.com/lejeunel/vignette/use-cases/image/raw"
	"github.com/lejeunel/vignette/use-cases/image/scroll"
	"github.com/lejeunel/vignette/use-cases/image/slice"
)

type Interactors struct {
	Ingest          ingest.Interactor
	IngestArchive   aig.Interactor
	Find            find.Interactor
	Slice           slice.Interactor
	List            list.Interactor
	Scroll          scroll.Interactor
	Raw             raw.Interactor
	Delete          delete.Interactor
	Copy            cp.Interactor
	DefaultPageSize int
	Authorizer      auth.Authorizer
}
