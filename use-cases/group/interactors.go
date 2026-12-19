package group

import (
	"github.com/lejeunel/vignette/use-cases/group/create"
	"github.com/lejeunel/vignette/use-cases/group/delete"
	"github.com/lejeunel/vignette/use-cases/group/find"
	"github.com/lejeunel/vignette/use-cases/group/list"
	"github.com/lejeunel/vignette/use-cases/group/update"
)

type Interactors struct {
	Find            find.Interactor
	Create          create.Interactor
	Delete          delete.Interactor
	List            list.Interactor
	Update          update.Interactor
	DefaultPageSize int
}
