package bootstrap

import (
	"testing"

	r "github.com/lejeunel/vignette/entities/role"
	fk "github.com/lejeunel/vignette/fakes"
	"github.com/stretchr/testify/assert"
)

func Setup() (Interactor, FakePresenter) {
	return New(
			&fk.UserRepo{},
			&fk.RoleRepo{},
			&fk.Tokenizer{},
			&fk.StringValidator{},
			&fk.StringValidator{},
		),
		FakePresenter{}
}

func TestNoopIfAdminRoleExists(t *testing.T) {
	itr, presenter := Setup()
	roleRepo := &fk.RoleRepo{}
	roleRepo.Create(r.NewRole(r.NewRoleId(), "admin"))
	itr.RoleRepo = roleRepo
	itr.Execute(t.Context(), Request{}, &presenter)
	assert.True(t, presenter.GotSuccess)
	assert.True(t, presenter.Got.Skipped)
}

func TestShouldCreateDefaultRoles(t *testing.T) {
	roleRepo := &fk.RoleRepo{}
	itr, presenter := Setup()
	itr.RoleRepo = roleRepo
	itr.Execute(t.Context(), Request{}, &presenter)
	for _, dr := range r.DefaultRoleNames {
		_, err := roleRepo.Find(dr.Name)
		assert.NoError(t, err)
	}
}

func TestInvalidPassword(t *testing.T) {
	itr, presenter := Setup()
	itr.PasswordValidator = &fk.StringValidator{Invalid: true}
	itr.Execute(t.Context(), Request{}, &presenter)
	assert.True(t, presenter.GotValidationErr)
}

func TestInvalidEmail(t *testing.T) {
	itr, presenter := Setup()
	itr.EmailValidator = &fk.StringValidator{Invalid: true}
	itr.Execute(t.Context(), Request{}, &presenter)
	assert.True(t, presenter.GotValidationErr)
}

func TestShouldCreateAdminUser(t *testing.T) {
	itr, presenter := Setup()
	id := "admin@mail.com"
	pw := "the-admin-password"
	userRepo := fk.NewUserRepo()
	itr.UserRepo = &userRepo
	itr.Execute(t.Context(), Request{id, pw}, &presenter)
	u, err := userRepo.Find(id)
	assert.NoError(t, err)
	assert.True(t, u.IsAdmin())
}
