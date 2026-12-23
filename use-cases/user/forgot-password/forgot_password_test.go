package forgot_password

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	usr "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/stretchr/testify/assert"
)

func TestNonExistingUserShouldFail(t *testing.T) {
	repo := fk.NewUserRepo()
	itr := New(&repo, 1, &fk.Tokenizer{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), "user", p)
	assert.True(t, p.GotNotFoundErr)
}

func TestShouldResetPreviousTokens(t *testing.T) {
	user := "user"
	currentToken := "current-token"
	newToken := "new-token"
	repo := fk.NewUserRepo()
	repo.Create(usr.NewUser(user).ToBase())
	repo.AddForgottenPasswordState([]byte(currentToken), user, time.Now())
	itr := New(&repo, 1, &fk.Tokenizer{GenerateToken: newToken})
	p := &FakePresenter{}
	itr.Execute(t.Context(), user, p)
	_, err := repo.FindResetPasswordState([]byte(currentToken))
	assert.ErrorIs(t, e.ErrNotFound, err)
}

func TestRequestForgottenPasswordToken(t *testing.T) {
	token := "new-token"
	user := "user"
	expiresInMinutes := 1
	repo := fk.NewUserRepo()
	repo.Create(usr.NewUser(user).ToBase())
	now := time.Now()
	itr := New(&repo,
		expiresInMinutes,
		&fk.Tokenizer{GenerateToken: token},
		WithClock(clockwork.NewFakeClockAt(now)))
	p := &FakePresenter{}
	itr.Execute(t.Context(), user, p)
	assert.Equal(t, token, p.Got.PasswordResetToken)
	assert.Equal(t, user, p.Got.Email)
	assert.Equal(t, user, p.Got.Id)
	r, err := repo.FindResetPasswordState([]byte(token))
	assert.NoError(t, err)
	assert.Equal(t, now.Add(time.Minute*time.Duration(expiresInMinutes)), *r.ExpiresAt)
}
