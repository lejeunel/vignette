package delete

import (
	"testing"

	r "github.com/lejeunel/vignette/entities/role"
	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(&fk.RoleRepo{}, &fk.UserRepo{}, WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), "", p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteNonExistingRoleShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.RoleRepo{}, &fk.UserRepo{})
	itr.Execute(t.Context(), "my-role", p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteRoleAssignedToUsersShouldFail(t *testing.T) {
	p := &FakePresenter{}
	roleRepo := fk.RoleRepo{}
	role := r.NewRole(r.NewRoleId(), "a-role")
	user := u.NewUser("a-user", u.WithRoles([]r.Role{role}))
	roleRepo.Create(role)
	userRepo := fk.UserRepo{}
	userRepo.Create(user.ToBase())
	itr := New(&roleRepo, &userRepo)
	itr.Execute(t.Context(), role.Name, p)
	assert.True(t, p.GotDependencyErr)
	assert.False(t, p.GotSuccess)
}

func TestHandleInternalErrorOnDelete(t *testing.T) {
	p := &FakePresenter{}
	repo := fk.RoleRepo{}
	role := r.NewRole(r.NewRoleId(), "a-role")
	repo.Create(role)
	repo.ErrOnDelete = e.ErrInternal
	itr := New(&repo, &fk.UserRepo{})
	itr.Execute(t.Context(), role.Name, p)
	assert.True(t, p.GotInternalErr)
}

func TestDeleteRole(t *testing.T) {
	p := &FakePresenter{}
	roleRepo := fk.RoleRepo{}
	role := r.NewRole(r.NewRoleId(), "a-role")
	roleRepo.Create(role)
	itr := New(&roleRepo, &fk.UserRepo{})
	itr.Execute(t.Context(), role.Name, p)
	assert.True(t, p.GotSuccess)
}
