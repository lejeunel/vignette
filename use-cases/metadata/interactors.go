package metadata

import (
	"github.com/lejeunel/vignette/use-cases/metadata/add"
	"github.com/lejeunel/vignette/use-cases/metadata/delete"
	"github.com/lejeunel/vignette/use-cases/metadata/list"
	"github.com/lejeunel/vignette/use-cases/metadata/read"
	"github.com/lejeunel/vignette/use-cases/metadata/update"
)

type Interactors struct {
	Add    add.Interactor
	Delete delete.Interactor
	Update update.Interactor
	List   list.Interactor
	Read   read.Interactor
}
