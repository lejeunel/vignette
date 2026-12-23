package update

import (
	"fmt"
	"testing"

	grp "github.com/lejeunel/vignette/entities/group"
	r "github.com/lejeunel/vignette/entities/role"
	usr "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(&fk.UserRepo{},
		&fk.GroupRepo{},
		&fk.RoleRepo{},
		WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{}, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestMissingUserShouldFail(t *testing.T) {
	group := grp.NewGroup(grp.NewGroupId(), "a-group")
	repo := fk.NewUserRepo()
	itr := New(&repo, &fk.GroupRepo{Existing: []grp.Group{group}}, &fk.RoleRepo{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Id: "user", Groups: []string{group.Name}}, p)
	fmt.Println(p.GotErr)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestMissingGroupShouldFail(t *testing.T) {
	itr := New(&fk.UserRepo{}, &fk.GroupRepo{}, &fk.RoleRepo{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Id: "user@example.com", Groups: []string{"my-group"}}, p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleErrorOnFindUser(t *testing.T) {
	group := grp.NewGroup(grp.NewGroupId(), "a-group")
	itr := New(
		&fk.UserRepo{ErrOnFind: e.ErrInternal},
		&fk.GroupRepo{Existing: []grp.Group{group}},
		&fk.RoleRepo{},
	)
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{}, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}

func TestAssignUserWhoIsAlreadyAssignedHasNoEffect(t *testing.T) {
	groups := []grp.Group{grp.NewGroup(grp.NewGroupId(), "a-group")}
	user := usr.NewUser("user@example.com",
		usr.WithGroups(groups))
	repo := fk.NewUserRepo()
	repo.Create(user.ToBase())
	group := grp.NewGroup(grp.NewGroupId(), "a-group")
	itr := New(&repo, &fk.GroupRepo{Existing: []grp.Group{group}}, &fk.RoleRepo{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Id: user.Id, Groups: []string{"a-group"}}, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, groups[0].Name, p.Got.Groups[0])
	assert.Nil(t, repo.GotNewGroup)
}

func TestUpdateGroups(t *testing.T) {
	groupA := grp.NewGroup(grp.NewGroupId(), "group-a")
	groupB := grp.NewGroup(grp.NewGroupId(), "group-b")
	groupC := grp.NewGroup(grp.NewGroupId(), "group-c")
	user := usr.NewUser("user@example.com",
		usr.WithGroups([]grp.Group{groupA}))
	repo := fk.NewUserRepo()
	repo.Create(user.ToBase())
	itr := New(
		&repo,
		&fk.GroupRepo{Existing: []grp.Group{groupA, groupB, groupC}},
		&fk.RoleRepo{},
	)
	p := &FakePresenter{}
	newGroups := []string{groupB.Name, groupC.Name}
	itr.Execute(t.Context(), Request{Id: user.Id, Groups: newGroups}, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, newGroups, repo.SetGroups_)
	assert.Equal(t, user.Id, repo.SetGroupsToUser)
}

func TestUpdateRoles(t *testing.T) {
	user := usr.NewUser("user@example.com",
		usr.WithRoles([]r.Role{r.NewRole(r.NewRoleId(), "a-role")}))
	newRole := "a-new-role"
	updatedRoles := []string{newRole}
	usrRepo := fk.NewUserRepo()
	usrRepo.Create(user.ToBase())
	roleRepo := &fk.RoleRepo{ExistingNames: []string{"a-role", "a-new-role"}}
	itr := New(&usrRepo, &fk.GroupRepo{}, roleRepo)
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Id: user.Id, Roles: []string{newRole}}, p)
	assert.True(t, p.GotSuccess)
	assert.Equal(t, updatedRoles, usrRepo.SetRoles_)
	assert.Equal(t, user.Id, usrRepo.SetRolesToUser)
}

func TestRemovingAdminWhenNoOtherAdminShouldFail(t *testing.T) {
	user := usr.NewUser("user@example.com",
		usr.WithRoles([]r.Role{r.NewRole(r.NewRoleId(), r.AdminRoleName)}))
	usrRepo := fk.NewUserRepo()
	usrRepo.Create(user.ToBase())
	roleRepo := &fk.RoleRepo{ExistingNames: []string{r.AdminRoleName}}
	itr := New(&usrRepo, &fk.GroupRepo{}, roleRepo)
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Id: user.Id, Roles: []string{}}, p)
	assert.True(t, p.GotValidationErr)
}
