package sqlite

import (
	gi "github.com/lejeunel/vignette/adapters/db/sqlite/group"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	grp "github.com/lejeunel/vignette/use-cases/group"
	"github.com/lejeunel/vignette/use-cases/group/create"
	"github.com/lejeunel/vignette/use-cases/group/delete"
	"github.com/lejeunel/vignette/use-cases/group/find"
	"github.com/lejeunel/vignette/use-cases/group/list"
	"github.com/lejeunel/vignette/use-cases/group/update"
)

func NewGroupInteractors(repo gi.GroupRepo, a auth.Interface) grp.Interactors {
	return grp.Interactors{
		Find:   find.New(repo),
		Create: create.New(repo, create.WithAuth(a)),
		Delete: delete.New(repo, delete.WithAuth(a)),
		List:   list.New(repo),
		Update: update.New(repo, update.WithAuth(a)),
	}
}
