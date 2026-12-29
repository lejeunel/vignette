package sqlite

import (
	ar "github.com/lejeunel/vignette/adapters/db/sqlite/annotation"
	lr "github.com/lejeunel/vignette/adapters/db/sqlite/label"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	lbl "github.com/lejeunel/vignette/use-cases/label"
	"github.com/lejeunel/vignette/use-cases/label/create"
	"github.com/lejeunel/vignette/use-cases/label/delete"
	"github.com/lejeunel/vignette/use-cases/label/find"
	"github.com/lejeunel/vignette/use-cases/label/list"
	"github.com/lejeunel/vignette/use-cases/label/update"
)

func NewLabelInteractors(
	labelRepo lr.LabelRepo,
	annotRepo ar.AnnotationRepo,
	defaultPageSize int,
	maxPageSize int,
	auth auth.Interface,
) lbl.Interactors {
	return lbl.Interactors{
		Find:   *find.New(labelRepo),
		Create: *create.New(labelRepo, create.WithAuth(auth)),
		Delete: *delete.New(labelRepo, annotRepo, delete.WithAuth(auth)),
		List:   *list.New(labelRepo, defaultPageSize, maxPageSize),
		Update: *update.New(labelRepo),
	}
}
