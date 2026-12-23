package userstore

import (
	"testing"

	g "github.com/lejeunel/vignette/entities/group"
	r "github.com/lejeunel/vignette/entities/role"
	u "github.com/lejeunel/vignette/entities/user"

	fk "github.com/lejeunel/vignette/fakes"
	"github.com/stretchr/testify/assert"
)

func TestFindUser(t *testing.T) {
	groups := []g.Group{g.NewGroup(g.NewGroupId(), "a-group")}
	roles := []r.Role{r.NewRole(r.NewRoleId(), "a-role")}
	user := u.NewUser("user@example.com", u.WithGroups(groups), u.WithRoles(roles))
	repo := fk.NewUserRepo()
	repo.Create(user.ToBase())
	store := UserStore{
		&repo,
		&fk.GroupRepo{Existing: groups},
		&fk.RoleRepo{ExistingRoles: roles},
	}

	r, err := store.Find(user.Id)
	assert.NoError(t, err)
	assert.Equal(t, groups, r.Groups)
	assert.Equal(t, roles, r.Roles)
}
