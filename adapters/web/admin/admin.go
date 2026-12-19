package admin

import (
	grp "github.com/lejeunel/vignette/adapters/web/admin/group"
	rl "github.com/lejeunel/vignette/adapters/web/admin/role"
	usr "github.com/lejeunel/vignette/adapters/web/admin/user"
	b "github.com/lejeunel/vignette/adapters/web/builders"
	cmp "github.com/lejeunel/vignette/adapters/web/components"
	"github.com/lejeunel/vignette/adapters/web/icons"
	rt "github.com/lejeunel/vignette/routes"
)

const (
	RolePage   string = "Roles"
	PolicyPage string = "Policies"
)

func NewPageBuilder(pb b.PageBuilder) b.PageBuilder {
	pb.SetActiveSection(cmp.NoPageActive)
	pb.AddSidebarTitle("Admin")
	pb.AddSidebarEntry(usr.PageName, icons.User, rt.AdminUsersUrl, false)
	pb.AddSidebarEntry(grp.PageName, icons.Group, rt.AdminGroupsUrl, false)
	pb.AddSidebarEntry(rl.PageName, icons.Rocket, rt.AdminRolesUrl, false)
	return pb
}
