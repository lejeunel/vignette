package user

import (
	b "github.com/lejeunel/vignette/adapters/web/builders"
	g "github.com/lejeunel/vignette/use-cases/group"
	r "github.com/lejeunel/vignette/use-cases/role"
	u "github.com/lejeunel/vignette/use-cases/user"
)

type Server struct {
	b.PaginatedListBuilder
	RowUrl          b.RowURL
	Users           u.Interactors
	Roles           r.Interactors
	Groups          g.Interactors
	DefaultPageSize int
}

func New(
	pb b.PageBuilder,
	usr u.Interactors,
	grp g.Interactors,
	rl r.Interactors,
	defaultPageSize int,
) Server {
	userPage := b.NewPaginatedListBuilder(pb, listUsersFields)
	userPage.ActivateSidebarEntry(PageName)
	return Server{userPage, b.NewRowURLWithId(UserUrl, "id"), usr, rl, grp, defaultPageSize}
}
