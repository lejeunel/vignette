package profile

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	"github.com/lejeunel/vignette/use-cases/profile/create"
	"github.com/lejeunel/vignette/use-cases/profile/delete"
	"github.com/lejeunel/vignette/use-cases/profile/find"
	"github.com/lejeunel/vignette/use-cases/profile/list"
	listall "github.com/lejeunel/vignette/use-cases/profile/list-all"
	"github.com/lejeunel/vignette/use-cases/profile/update"
)

type Interactors struct {
	Find            find.Interactor
	Create          create.Interactor
	Delete          delete.Interactor
	List            list.Interactor
	ListAll         listall.Interactor
	Update          update.Interactor
	DefaultPageSize int
	Authorizer      auth.Authorizer
}
