package delete

import (
	"testing"

	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestHandleAuthError(t *testing.T) {
	itr := New(&fk.UserRepo{}, WithAuth(fk.Auth{ErrOnAuth: e.ErrAuthorization}))
	p := &FakePresenter{}
	itr.Execute(t.Context(), "user@example.com", p)
	assert.True(t, p.GotAuthErr)
	assert.False(t, p.GotSuccess)
}

func TestDeletingMissingUserShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.UserRepo{})
	itr.Execute(t.Context(), "user@example.com", p)
	assert.True(t, p.GotNotFoundErr)
	assert.False(t, p.GotSuccess)
}

func TestDeletingMyselfShouldFail(t *testing.T) {
	p := &FakePresenter{}
	id := "user@example.com"
	repo := fk.NewUserRepo()
	repo.Create(u.NewUser(id).ToBase())
	itr := New(&repo)
	itr.Execute(u.AppendUserToContext(t.Context(), u.NewUser(id)), id, p)
	assert.True(t, p.GotForbiddenErr)
	assert.False(t, p.GotSuccess)
}

func TestDeleteUser(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("admin@mail.com")
	userToDelete := u.NewUser("user@example.com")
	repo := fk.NewUserRepo()
	repo.Create(userToDelete.ToBase())
	itr := New(&repo)
	itr.Execute(u.AppendUserToContext(t.Context(), user), userToDelete.Id, p)
	assert.True(t, p.GotSuccess)
	_, err := repo.Find(userToDelete.Id)
	assert.ErrorIs(t, err, e.ErrNotFound)
}

func TestHandleInternalError(t *testing.T) {
	p := &FakePresenter{}
	repo := fk.NewUserRepo()
	user := u.NewUser("test-user")
	repo.Create(user.ToBase())
	repo.ErrOnDelete = e.ErrInternal
	itr := New(&repo)
	itr.Execute(t.Context(), user.Id, p)
	assert.True(t, p.GotInternalErr)
	assert.False(t, p.GotSuccess)
}
