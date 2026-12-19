package sqlite

import (
	cr "github.com/lejeunel/vignette/adapters/db/sqlite/collection"
	ir "github.com/lejeunel/vignette/adapters/db/sqlite/image"
	mr "github.com/lejeunel/vignette/adapters/db/sqlite/metadata"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	kv "github.com/lejeunel/vignette/modules/string-validator"
	vv "github.com/lejeunel/vignette/modules/value-validator"
	mu "github.com/lejeunel/vignette/use-cases/metadata"
	"github.com/lejeunel/vignette/use-cases/metadata/add"
	"github.com/lejeunel/vignette/use-cases/metadata/delete"
	"github.com/lejeunel/vignette/use-cases/metadata/list"
	"github.com/lejeunel/vignette/use-cases/metadata/read"
	"github.com/lejeunel/vignette/use-cases/metadata/update"
)

func NewMetadataInteractors(
	is add.ImageStore,
	mr mr.MetaRepo,
	cr cr.CollectionRepo,
	ir ir.ImageRepo,
	auth auth.Interface,
) mu.Interactors {
	return mu.Interactors{
		Add: add.New(
			is,
			mr,
			kv.NewNameValidator(),
			vv.BaseTypeValidator{},
			add.WithAuth(auth),
		),
		Delete: delete.New(cr, mr, delete.WithAuth(auth)),
		Update: update.New(cr, ir, mr, update.WithAuth(auth)),
		List:   list.New(mr),
		Read:   read.New(cr, ir, mr),
	}
}
