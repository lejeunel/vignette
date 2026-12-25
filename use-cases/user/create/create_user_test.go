package create

import (
	"testing"

	grp "github.com/lejeunel/vignette/entities/group"
	rl "github.com/lejeunel/vignette/entities/role"
	usr "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func Setup() (Interactor, FakePresenter) {
	userRepo := fk.NewUserRepo()
	itr := New(&userRepo, &fk.GroupRepo{}, &fk.RoleRepo{}, &fk.Tokenizer{},
		&fk.Tokenizer{}, &fk.StringValidator{})
	p := FakePresenter{}
	return itr, p
}

func TestHandleAuthError(t *testing.T) {
	itr, presenter := Setup()
	itr.Auth = fk.Auth{ErrOnAuth: e.ErrAuthorization}
	itr.Execute(t.Context(), Request{}, &presenter)
	assert.True(t, presenter.GotAuthErr)
	assert.False(t, presenter.GotSuccess)
}

func TestHandleDuplicateError(t *testing.T) {
	userId := "user@example.com"
	itr, presenter := Setup()
	repo := fk.NewUserRepo()
	repo.Create(usr.NewUser(userId).ToBase())
	itr.UserRepo = &repo
	itr.Execute(t.Context(), Request{Id: userId}, &presenter)
	assert.True(t, presenter.GotDuplicationErr)
	assert.False(t, presenter.GotSuccess)
}

func TestFailOnInvalidId(t *testing.T) {
	itr, presenter := Setup()
	itr.IdValidator = &fk.StringValidator{Invalid: true}
	itr.Execute(t.Context(), Request{Id: "an-id"}, &presenter)
	assert.True(t, presenter.GotValidationErr)
	assert.False(t, presenter.GotSuccess)
}

func TestCreateWithTokenHash(t *testing.T) {
	itr, presenter := Setup()
	token := "the-token"
	userRepo := fk.NewUserRepo()
	itr.UserRepo = &userRepo
	tz := fk.Tokenizer{GenerateToken: token}
	itr.APITokenGenerator = &tz
	itr.Execute(t.Context(), Request{Id: "user"}, &presenter)
	r, _ := userRepo.Find("user")
	assert.Equal(t, tz.Hash(token), r.HashPAT)
}

func TestCreateWithRandomPassword(t *testing.T) {
	userRepo := fk.NewUserRepo()
	password := "a-password"
	itr, presenter := Setup()
	tz := fk.Tokenizer{GenerateToken: password}
	itr.PasswordGenerator = &tz
	itr.UserRepo = &userRepo
	itr.Execute(t.Context(), Request{Id: "user"}, &presenter)
	r, _ := userRepo.Find("user")
	assert.Equal(t, tz.Hash(password), r.HashPassword)
}

func TestCreateWithCustomPassword(t *testing.T) {
	itr, presenter := Setup()
	password := "a-password"
	userRepo := fk.NewUserRepo()
	tz := &fk.Tokenizer{}
	itr.UserRepo = &userRepo
	itr.PasswordGenerator = tz
	itr.Execute(t.Context(), Request{Id: "user", Password: &password}, &presenter)
	r, _ := userRepo.Find("user")
	assert.Equal(t, tz.Hash(password), r.HashPassword)
}

func TestCreateWithRolesAndGroups(t *testing.T) {
	role := rl.NewRole(rl.NewRoleId(), "a-role")
	group := grp.NewGroup(grp.NewGroupId(), "a-group")
	groupRepo := &fk.GroupRepo{}
	groupRepo.Create(group)
	roleRepo := &fk.RoleRepo{}
	roleRepo.Create(role)
	userRepo := fk.NewUserRepo()
	itr, presenter := Setup()
	itr.UserRepo = &userRepo
	itr.GroupRepo = groupRepo
	itr.RoleRepo = roleRepo
	itr.Execute(
		t.Context(),
		Request{Id: "user", Roles: &[]string{role.Name}, Groups: &[]string{group.Name}},
		&presenter,
	)
	r, _ := userRepo.Find("user")
	assert.True(t, presenter.GotSuccess)
	assert.Equal(t, role.Name, r.Roles[0])
	assert.Equal(t, group.Name, r.Groups[0])
}

func TestMissingGroupShouldFail(t *testing.T) {
	itr, presenter := Setup()
	groups := []string{"missing-group"}
	userRepo := fk.NewUserRepo()
	itr.UserRepo = &userRepo
	itr.Execute(t.Context(), Request{Id: "user", Groups: &groups}, &presenter)
	assert.True(t, presenter.GotNotFoundErr)
	assert.False(t, presenter.GotSuccess)
	_, err := userRepo.Find("user")
	assert.ErrorIs(t, e.ErrNotFound, err)
}

func TestMissingRoleShouldFail(t *testing.T) {
	itr, presenter := Setup()
	roles := []string{"missing-role"}
	userRepo := fk.NewUserRepo()
	itr.UserRepo = &userRepo
	itr.Execute(t.Context(), Request{Id: "user", Roles: &roles}, &presenter)
	assert.True(t, presenter.GotNotFoundErr)
	assert.False(t, presenter.GotSuccess)
	_, err := userRepo.Find("user")
	assert.ErrorIs(t, e.ErrNotFound, err)
}

func TestHandleErrorOnCheckingGroupExistence(t *testing.T) {
	itr, presenter := Setup()
	groups := []string{"a-group"}
	userRepo := fk.NewUserRepo()
	groupRepo := &fk.GroupRepo{ErrOnExists: e.ErrInternal}
	itr.UserRepo = &userRepo
	itr.GroupRepo = groupRepo
	itr.Execute(t.Context(), Request{Id: "user", Groups: &groups}, &presenter)
	assert.True(t, presenter.GotInternalErr)
	assert.False(t, presenter.GotSuccess)
	_, err := userRepo.Find("user")
	assert.ErrorIs(t, e.ErrNotFound, err)
}

func TestHandleErrorOnCheckingRoleExistence(t *testing.T) {
	itr, presenter := Setup()
	roles := []string{"a-role"}
	userRepo := fk.NewUserRepo()
	roleRepo := &fk.RoleRepo{ErrOnExists: e.ErrInternal}
	itr.UserRepo = &userRepo
	itr.RoleRepo = roleRepo
	itr.Execute(t.Context(), Request{Id: "user", Roles: &roles}, &presenter)
	assert.True(t, presenter.GotInternalErr)
	assert.False(t, presenter.GotSuccess)
	_, err := userRepo.Find("user")
	assert.ErrorIs(t, e.ErrNotFound, err)
}
