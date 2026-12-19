package sqlite

import (
	infra "github.com/lejeunel/vignette/adapters/db/sqlite/label"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	lbl "github.com/lejeunel/vignette/use-cases/label"
	"github.com/lejeunel/vignette/use-cases/label/create"
	"github.com/lejeunel/vignette/use-cases/label/delete"
	"github.com/lejeunel/vignette/use-cases/label/find"
	"github.com/lejeunel/vignette/use-cases/label/list"
	"github.com/lejeunel/vignette/use-cases/label/update"
)

func NewLabelInteractors(
	repo infra.LabelRepo,
	defaultPageSize int,
	maxPageSize int,
	auth auth.Interface,
) lbl.Interactors {
	return lbl.Interactors{
		Find:   *find.New(repo),
		Create: *create.New(repo, create.WithAuth(auth)),
		Delete: *delete.New(repo, delete.WithAuth(auth)),
		List:   *list.New(repo, defaultPageSize, maxPageSize),
		Update: *update.New(repo),
	}
}
