package label

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	"github.com/lejeunel/vignette/use-cases/label/create"
	"github.com/lejeunel/vignette/use-cases/label/delete"
	"github.com/lejeunel/vignette/use-cases/label/find"
	"github.com/lejeunel/vignette/use-cases/label/list"
	"github.com/lejeunel/vignette/use-cases/label/update"
)

type Interactors struct {
	Find            find.Interactor
	Create          create.Interactor
	Delete          delete.Interactor
	List            list.Interactor
	Update          update.Interactor
	DefaultPageSize int
	Authorizer      auth.Authorizer
}
