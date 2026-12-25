package create

import (
	"testing"

	rl "github.com/lejeunel/vignette/entities/role"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(&fk.RoleRepo{}, &fk.Auth{ErrOnAuth: e.ErrAuthorization})
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{}, p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestCreateRoleWithDuplicateNameShouldFail(t *testing.T) {
	name := "my-role"
	p := &FakePresenter{}
	repo := fk.RoleRepo{}
	repo.Create(rl.NewRole(rl.NewRoleId(), name))
	itr := New(&repo, &fk.Auth{})
	itr.Execute(t.Context(), Request{Name: name}, p)
	assert.True(t, p.GotDuplicationErr)
	assert.False(t, p.GotSuccess)
}

func TestCreateWithInvalidNameShouldFail(t *testing.T) {
	name := "my-role%/"
	p := &FakePresenter{}
	itr := New(&fk.RoleRepo{}, &fk.Auth{},
		WithNameValidator(&fk.StringValidator{Invalid: true}))
	itr.Execute(t.Context(), Request{Name: name}, p)
	assert.True(t, p.GotValidationErr)
}

func TestCreateWithInvalidMethodShouldFail(t *testing.T) {
	name := "my-role"
	p := &FakePresenter{}
	itr := New(&fk.RoleRepo{}, &fk.Auth{ExistingMethods: []string{"a-method"}})
	itr.Execute(t.Context(), Request{Name: name, Methods: []string{"a-non-existing-method"}}, p)
	assert.True(t, p.GotValidationErr)
}

func TestCreate(t *testing.T) {
	p := &FakePresenter{}
	repo := &fk.RoleRepo{}
	itr := New(repo, &fk.Auth{ExistingMethods: []string{"a-method"}})
	methods := []string{"a-method"}
	description := "a-description"
	name := "a-role"
	req := Request{Name: name, Description: &description, Methods: methods}
	itr.Execute(t.Context(), req, p)
	r, err := repo.Find(name)
	assert.NoError(t, err)
	assert.Equal(t, req.Name, r.Name)
	assert.Equal(t, req.Description, r.Description)
	assert.Equal(t, req.Methods, r.Methods)
}
