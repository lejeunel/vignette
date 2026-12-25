package sqlite

import (
	ri "github.com/lejeunel/vignette/adapters/db/sqlite/role"
	ui "github.com/lejeunel/vignette/adapters/db/sqlite/user"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	r "github.com/lejeunel/vignette/use-cases/role"
	"github.com/lejeunel/vignette/use-cases/role/create"
	"github.com/lejeunel/vignette/use-cases/role/delete"
	"github.com/lejeunel/vignette/use-cases/role/find"
	"github.com/lejeunel/vignette/use-cases/role/list"
	"github.com/lejeunel/vignette/use-cases/role/update"
)

func NewRoleInteractors(
	roleRepo ri.RoleRepo,
	userRepo ui.UserRepo,
	a auth.Interface,
) r.Interactors {
	return r.Interactors{
		Find:   find.New(roleRepo),
		Create: create.New(roleRepo, a),
		Delete: delete.New(roleRepo, userRepo, delete.WithAuth(a)),
		List:   list.New(roleRepo),
		Update: update.New(roleRepo, update.WithAuth(a)),
	}
}
