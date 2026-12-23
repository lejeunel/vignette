package change_password

import (
	"testing"

	u "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestPasswordMismatchShouldFail(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("user@example.com").ToBase()
	repo := fk.NewUserRepo()
	repo.Create(user)
	itr := New(&repo, &fk.Tokenizer{}, &fk.StringValidator{})
	itr.Execute(t.Context(), Request{Id: user.Id, FirstPassword: "1", SecondPassword: "2"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrPasswordMismatch)
}

func TestInvalidPasswordShouldFail(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("user@example.com").ToBase()
	repo := fk.NewUserRepo()
	repo.Create(user)
	itr := New(&repo, &fk.Tokenizer{}, &fk.StringValidator{Invalid: true})
	itr.Execute(t.Context(), Request{Id: user.Id, FirstPassword: "1", SecondPassword: "1"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrInvalidPassword)
}

func TestHandleErrorOnUpdatePassword(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("user@example.com").ToBase()
	repo := fk.NewUserRepo()
	repo.Create(user)
	repo.ErrOnUpdatePassword = e.ErrInternal
	itr := New(&repo, &fk.Tokenizer{}, &fk.StringValidator{})
	itr.Execute(t.Context(), Request{Id: user.Id, FirstPassword: "1", SecondPassword: "1"}, p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestFailWhenCurrentPasswordIsWrong(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("user@mail.com").ToBase()
	repo := fk.NewUserRepo()
	repo.Create(user)
	itr := New(&repo, &fk.Tokenizer{FailVerify: true}, &fk.StringValidator{})
	current := "asdf"
	itr.Execute(t.Context(),
		Request{Id: user.Id, CurrentPassword: current, FirstPassword: "1", SecondPassword: "1"}, p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrInvalidPassword)
}

func TestChangePassword(t *testing.T) {
	p := &FakePresenter{}
	user := u.NewUser("user@mail.com").ToBase()
	pw := "new-password"
	repo := fk.NewUserRepo()
	repo.Create(user)
	tz := fk.Tokenizer{}
	itr := New(&repo, &tz, &fk.StringValidator{})
	itr.Execute(t.Context(), Request{Id: user.Id, FirstPassword: pw, SecondPassword: pw}, p)
	assert.True(t, p.GotSuccess)
	r, err := repo.Find(user.Id)
	assert.NoError(t, err)
	assert.Equal(t, tz.Hash(pw), r.HashPassword)
}
