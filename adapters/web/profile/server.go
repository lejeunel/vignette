package profile

import (
	b "github.com/lejeunel/vignette/adapters/web/builders"

	pick "github.com/lejeunel/vignette/use-cases/annotate/pick-label"
	"github.com/lejeunel/vignette/use-cases/profile/create"
	"github.com/lejeunel/vignette/use-cases/profile/delete"
	"github.com/lejeunel/vignette/use-cases/profile/find"
	"github.com/lejeunel/vignette/use-cases/profile/list"
	"github.com/lejeunel/vignette/use-cases/profile/update"
)

type Server struct {
	b.PageBuilder
	b.RowURL
	DefaultPageSize  int
	ListItr          list.Interactor
	ListAllLabelsItr pick.Interactor
	CreateItr        create.Interactor
	UpdateItr        update.Interactor
	DeleteItr        delete.Interactor
	FindItr          find.Interactor
}

func New(
	pb b.PageBuilder,
	defaultPageSize int,
	c create.Interactor,
	l list.Interactor,
	llbl pick.Interactor,
	u update.Interactor,
	d delete.Interactor,
	f find.Interactor,
) Server {
	return Server{
		pb,
		b.NewRowURLWithId(ProfileUrl, resourceUrlFieldName),
		defaultPageSize,
		l,
		llbl,
		c,
		u,
		d,
		f,
	}
}
