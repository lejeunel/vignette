package sqlite

import (
	sqlitegrp "github.com/lejeunel/vignette/adapters/db/sqlite/group"
	sqliterol "github.com/lejeunel/vignette/adapters/db/sqlite/role"
	sqliteusr "github.com/lejeunel/vignette/adapters/db/sqlite/user"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	ev "github.com/lejeunel/vignette/modules/email-validator"
	pw "github.com/lejeunel/vignette/modules/password-validator"
	tk "github.com/lejeunel/vignette/modules/token"
	usrs "github.com/lejeunel/vignette/modules/user-store"
	usr "github.com/lejeunel/vignette/use-cases/user"
	cpw "github.com/lejeunel/vignette/use-cases/user/change-password"
	"github.com/lejeunel/vignette/use-cases/user/create"
	"github.com/lejeunel/vignette/use-cases/user/delete"
	"github.com/lejeunel/vignette/use-cases/user/find"
	fp "github.com/lejeunel/vignette/use-cases/user/forgot-password"
	"github.com/lejeunel/vignette/use-cases/user/list"
	rt "github.com/lejeunel/vignette/use-cases/user/renew-access-token"
	rfpw "github.com/lejeunel/vignette/use-cases/user/reset-forgotten-password"
	upr "github.com/lejeunel/vignette/use-cases/user/update-privileges"
)

func NewUserInteractors(
	userRepo sqliteusr.UserRepo,
	userStore usrs.UserStore,
	grpRepo sqlitegrp.GroupRepo,
	roleRepo sqliterol.RoleRepo,
	ApitokenGen create.APITokenGenerator,
	forgotPasswordTokenGen fp.TokenGenerator,
	passwordValidator pw.PasswordValidator,
	emailValidator ev.EmailValidator,
	passwordHasher tk.TokenHasher,
	passwordVerifier cpw.TokenVerifier,
	forgotPassworkTokenExpirationMinutes int,
	pwGen create.PasswordGenerator,
	auth auth.Interface,
) usr.Interactors {
	return usr.Interactors{
		Find: find.New(userStore, find.WithAuth(auth)),
		Create: create.New(
			userRepo,
			grpRepo,
			roleRepo,
			ApitokenGen,
			pwGen,
			emailValidator,
			create.WithAuth(auth),
		),
		Delete:           delete.New(userRepo, delete.WithAuth(auth)),
		List:             list.New(userStore, list.WithAuth(auth)),
		RenewToken:       rt.New(userRepo, ApitokenGen),
		UpdatePrivileges: upr.New(userRepo, grpRepo, roleRepo, upr.WithAuth(auth)),
		RequestForgottenPassword: fp.New(
			userRepo,
			forgotPassworkTokenExpirationMinutes,
			forgotPasswordTokenGen,
		),
		ResetForgottenPassword: rfpw.New(userRepo, passwordHasher, passwordValidator),
		ChangePassword:         cpw.New(userRepo, passwordVerifier, passwordValidator),
	}
}
