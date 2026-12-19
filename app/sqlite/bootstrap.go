package sqlite

import (
	rr "github.com/lejeunel/vignette/adapters/db/sqlite/role"
	ur "github.com/lejeunel/vignette/adapters/db/sqlite/user"
	ev "github.com/lejeunel/vignette/modules/email-validator"
	pw "github.com/lejeunel/vignette/modules/password-validator"
	tk "github.com/lejeunel/vignette/modules/token"
	bst "github.com/lejeunel/vignette/use-cases/bootstrap"
)

func NewBootstrapInteractor(userRepo ur.UserRepo, roleRepo rr.RoleRepo,
	t tk.TokenHasher, pv pw.PasswordValidator, ev ev.EmailValidator,
) bst.Interactor {
	return bst.New(userRepo, roleRepo, t, pv, ev)
}
