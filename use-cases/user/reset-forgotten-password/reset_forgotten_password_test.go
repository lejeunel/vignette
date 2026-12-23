package reset_forgotten_password

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	usr "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestNonExistingTokenShouldFail(t *testing.T) {
	repo := fk.NewUserRepo()
	itr := New(&repo, &fk.Tokenizer{}, &fk.StringValidator{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), Request{Token: "the-token"}, p)
	assert.True(t, p.GotNotFoundErr)
}

func TestPasswordMismatchShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.UserRepo{}, &fk.Tokenizer{}, &fk.StringValidator{})
	itr.Execute(t.Context(), Request{FirstPassword: "1", SecondPassword: "2"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrPasswordMismatch)
}

func TestInvalidPasswordShouldFail(t *testing.T) {
	p := &FakePresenter{}
	itr := New(&fk.UserRepo{}, &fk.Tokenizer{}, &fk.StringValidator{Invalid: true})
	itr.Execute(t.Context(), Request{FirstPassword: "1", SecondPassword: "1"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrInvalidPassword)
}

func TestExpiredStateShouldFail(t *testing.T) {
	p := &FakePresenter{}

	token := "the-token"
	hash := []byte(token)
	user := "user"
	expiresAt := time.Now()
	repo := fk.NewUserRepo()
	repo.AddForgottenPasswordState(hash, user, expiresAt)

	itr := New(&repo, &fk.Tokenizer{}, &fk.StringValidator{},
		WithClock(clockwork.NewFakeClockAt(expiresAt.Add(time.Hour))))
	itr.Execute(t.Context(), Request{Token: token, FirstPassword: "1", SecondPassword: "1"}, p)
	assert.ErrorIs(t, p.GotErr, e.ErrExpiredToken)
}

func TestHandleErrorOnUpdatePassword(t *testing.T) {
	p := &FakePresenter{}
	user := "user"
	token := "the-token"
	expiresAt := time.Now().Add(time.Hour)
	repo := fk.NewUserRepo()
	repo.AddForgottenPasswordState([]byte(token), user, expiresAt)
	repo.ErrOnUpdatePassword = e.ErrInternal
	itr := New(
		&repo,
		&fk.Tokenizer{},
		&fk.StringValidator{},
	)
	itr.Execute(t.Context(), Request{Token: token, FirstPassword: "1", SecondPassword: "1"}, p)
	assert.False(t, p.GotSuccess)
	assert.ErrorIs(t, p.GotErr, e.ErrInternal)
}

func TestUpdatePassword(t *testing.T) {
	p := &FakePresenter{}
	token := "the-token"
	password := "the-password"
	user := usr.NewUser("user")
	expiresAt := time.Now()
	repo := fk.NewUserRepo()
	repo.Create(user.ToBase())
	tz := fk.Tokenizer{}
	repo.AddForgottenPasswordState(tz.Hash(token), user.Id, expiresAt.Add(time.Hour))
	itr := New(&repo, &tz, &fk.StringValidator{})
	itr.Execute(
		t.Context(),
		Request{Token: token, FirstPassword: password, SecondPassword: password},
		p,
	)
	assert.True(t, p.GotSuccess)
	r, err := repo.Find(user.Id)
	assert.NoError(t, err)
	assert.Equal(t, tz.Hash(password), r.HashPassword)
}
