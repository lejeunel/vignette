package collection

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	"github.com/lejeunel/vignette/use-cases/collection/clone"
	"github.com/lejeunel/vignette/use-cases/collection/create"
	"github.com/lejeunel/vignette/use-cases/collection/delete"
	"github.com/lejeunel/vignette/use-cases/collection/find"
	"github.com/lejeunel/vignette/use-cases/collection/list"
	"github.com/lejeunel/vignette/use-cases/collection/update"
)

type Interactors struct {
	Find            find.Interactor
	Create          create.Interactor
	Delete          delete.Interactor
	List            list.Interactor
	Update          update.Interactor
	Clone           clone.Interactor
	DefaultPageSize int
	Authorizer      auth.Authorizer
}
