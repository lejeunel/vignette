package group

import (
	b "github.com/lejeunel/vignette/adapters/web/builders"
	g "github.com/lejeunel/vignette/use-cases/group"
)

type Server struct {
	Page   b.PaginatedListBuilder
	RowUrl b.RowURL
	Groups g.Interactors
}

func New(pb b.PageBuilder, grp g.Interactors) Server {
	groupPage := b.NewPaginatedListBuilder(pb, listGroupsFields)
	groupPage.ActivateSidebarEntry(PageName)
	return Server{groupPage, b.NewRowURLWithId(GroupRowUrl, resourceUrlFieldName), grp}
}
