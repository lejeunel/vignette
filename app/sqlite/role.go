package sqlite

import (
	ri "github.com/lejeunel/vignette/adapters/db/sqlite/role"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	r "github.com/lejeunel/vignette/use-cases/role"
	"github.com/lejeunel/vignette/use-cases/role/create"
	"github.com/lejeunel/vignette/use-cases/role/delete"
	"github.com/lejeunel/vignette/use-cases/role/find"
	"github.com/lejeunel/vignette/use-cases/role/list"
	"github.com/lejeunel/vignette/use-cases/role/update"
)

func NewRoleInteractors(repo ri.RoleRepo, a auth.Interface) r.Interactors {
	return r.Interactors{
		Find:   find.New(repo),
		Create: create.New(repo, a),
		Delete: delete.New(repo, delete.WithAuth(a)),
		List:   list.New(repo),
		Update: update.New(repo, update.WithAuth(a)),
	}
}
