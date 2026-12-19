package sqlite

import (
	"log/slog"

	"github.com/jmoiron/sqlx"
	"github.com/jonboulle/clockwork"
	ar "github.com/lejeunel/vignette/adapters/db/sqlite/annotation"
	cr "github.com/lejeunel/vignette/adapters/db/sqlite/collection"
	gr "github.com/lejeunel/vignette/adapters/db/sqlite/group"
	ir "github.com/lejeunel/vignette/adapters/db/sqlite/image"
	pr "github.com/lejeunel/vignette/adapters/db/sqlite/profile"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	el "github.com/lejeunel/vignette/modules/event-logger"
	ims "github.com/lejeunel/vignette/modules/image-store"
	q "github.com/lejeunel/vignette/modules/job-queue"
	v "github.com/lejeunel/vignette/modules/string-validator"
	clc "github.com/lejeunel/vignette/use-cases/collection"
	"github.com/lejeunel/vignette/use-cases/collection/clone"
	"github.com/lejeunel/vignette/use-cases/collection/create"
	"github.com/lejeunel/vignette/use-cases/collection/delete"
	"github.com/lejeunel/vignette/use-cases/collection/find"
	"github.com/lejeunel/vignette/use-cases/collection/list"
	"github.com/lejeunel/vignette/use-cases/collection/update"
)

func NewCollectionInteractors(
	db *sqlx.DB,
	cr cr.CollectionRepo,
	ir ir.ImageRepo,
	ar ar.AnnotationRepo,
	gr gr.GroupRepo,
	pr pr.ProfileRepo,
	ims ims.ImageStore,
	el el.EventLogger,
	logger slog.Logger,
	pageSize int, auth auth.Interface,
	jobQueue q.JobQueue,
) clc.Interactors {
	return clc.Interactors{
		Find: find.New(cr),
		Create: create.New(cr, gr, pr, create.WithNameValidator(v.NewNameValidator()),
			create.WithClock(clockwork.NewRealClock()), create.WithAuth(auth)),
		Delete: delete.New(ims, ir, cr,
			jobQueue, el, logger, delete.WithAuth(auth)),
		List:   list.New(cr, pageSize, pageSize),
		Update: update.New(cr, gr, pr, update.WithAuth(auth)),
		Clone: clone.New(
			ims,
			ir,
			cr,
			gr,
			el,
			logger,
			jobQueue,
		),
	}
}
