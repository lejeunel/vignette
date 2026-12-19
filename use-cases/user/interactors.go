package user

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	cpw "github.com/lejeunel/vignette/use-cases/user/change-password"
	"github.com/lejeunel/vignette/use-cases/user/create"
	"github.com/lejeunel/vignette/use-cases/user/delete"
	"github.com/lejeunel/vignette/use-cases/user/find"
	fp "github.com/lejeunel/vignette/use-cases/user/forgot-password"
	"github.com/lejeunel/vignette/use-cases/user/list"
	rat "github.com/lejeunel/vignette/use-cases/user/renew-access-token"
	rfpw "github.com/lejeunel/vignette/use-cases/user/reset-forgotten-password"
	upr "github.com/lejeunel/vignette/use-cases/user/update-privileges"
)

type Interactors struct {
	Find                     find.Interactor
	Create                   create.Interactor
	Delete                   delete.Interactor
	List                     list.Interactor
	RenewToken               rat.Interactor
	UpdatePrivileges         upr.Interactor
	RequestForgottenPassword fp.Interactor
	ResetForgottenPassword   rfpw.Interactor
	ChangePassword           cpw.Interactor
	DefaultPageSize          int
	Authorizer               auth.Authorizer
}
