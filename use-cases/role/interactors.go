package role

import (
	"github.com/lejeunel/vignette/use-cases/role/create"
	"github.com/lejeunel/vignette/use-cases/role/delete"
	"github.com/lejeunel/vignette/use-cases/role/find"
	"github.com/lejeunel/vignette/use-cases/role/list"
	"github.com/lejeunel/vignette/use-cases/role/update"
)

type Interactors struct {
	Find            find.Interactor
	Create          create.Interactor
	Delete          delete.Interactor
	List            list.Interactor
	Update          update.Interactor
	DefaultPageSize int
}
