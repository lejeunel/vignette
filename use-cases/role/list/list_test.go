package list

import (
	"testing"

	r "github.com/lejeunel/vignette/entities/role"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleInternalErrOnList(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.RoleRepo{ErrOnList: e.ErrInternal})
	itr.Execute(t.Context(), p)
	assert.Equal(t, p.GotInternalErr, true)
	assert.Equal(t, p.GotSuccess, false)
}

func TestList(t *testing.T) {
	p := &FakePresenter{}
	r0 := r.NewRole(r.NewRoleId(), "a-role", r.WithMethods([]string{"a-method"}))
	r1 := r.NewRole(r.NewRoleId(), "another-role")
	repo := &fk.RoleRepo{}
	repo.Create(r0)
	repo.Create(r1)
	itr := New(repo)
	itr.Execute(t.Context(), p)
	assert.Equal(t, 2, len(p.Got))
	assert.Equal(t, 1, len(p.Got[0].Methods))
}
