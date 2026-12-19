package sqlite

import (
	"log/slog"

	anrepo "github.com/lejeunel/vignette/adapters/db/sqlite/annotation"
	clrepo "github.com/lejeunel/vignette/adapters/db/sqlite/collection"
	imrepo "github.com/lejeunel/vignette/adapters/db/sqlite/image"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	el "github.com/lejeunel/vignette/modules/event-logger"
	fs "github.com/lejeunel/vignette/modules/file-store"
	ims "github.com/lejeunel/vignette/modules/image-store"
	q "github.com/lejeunel/vignette/modules/job-queue"
	im "github.com/lejeunel/vignette/use-cases/image"
	cp "github.com/lejeunel/vignette/use-cases/image/copy"
	"github.com/lejeunel/vignette/use-cases/image/delete"
	"github.com/lejeunel/vignette/use-cases/image/find"
	ing "github.com/lejeunel/vignette/use-cases/image/ingest"
	ia "github.com/lejeunel/vignette/use-cases/image/ingest-archive"
	"github.com/lejeunel/vignette/use-cases/image/list"
	"github.com/lejeunel/vignette/use-cases/image/raw"
	"github.com/lejeunel/vignette/use-cases/image/scroll"
	"github.com/lejeunel/vignette/use-cases/image/slice"
)

func NewImageInteractors(
	imr imrepo.ImageRepo,
	clr clrepo.CollectionRepo,
	anr anrepo.AnnotationRepo,
	ims ims.ImageStore,
	imfs fs.FileStore,
	tmpfs fs.LocalFileStore,
	imageIngester ing.Ingester,
	archiveIngester ia.ArchiveIngester,
	fv slice.FilterValidator,
	ov slice.OrderingValidator,
	maxArchiveMB int64,
	el el.EventLogger,
	logger slog.Logger,
	defaultPageSize int,
	maxPageSize int,
	auth auth.Interface,
	jobQueue q.JobQueue,
) im.Interactors {
	return im.Interactors{
		Ingest: *ing.New(imageIngester, clr, ing.WithAuth(auth)),
		IngestArchive: ia.New(
			archiveIngester,
			clr,
			tmpfs,
			el,
			logger,
			jobQueue,
			maxArchiveMB,
			ia.WithAuth(auth),
		),
		Find:   find.New(ims),
		Raw:    raw.New(imfs, imr),
		Slice:  slice.New(ims, fv, ov, defaultPageSize, maxPageSize),
		List:   list.New(ims, defaultPageSize, maxPageSize),
		Scroll: scroll.New(imr, fv, ov),
		Delete: delete.New(ims, delete.WithAuth(auth)),
		Copy:   cp.New(ims, clr, cp.WithAuth(auth)),
	}
}
