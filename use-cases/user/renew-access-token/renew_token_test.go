package renew_token

import (
	"testing"

	usr "github.com/lejeunel/vignette/entities/user"
	fk "github.com/lejeunel/vignette/fakes"
	"github.com/stretchr/testify/assert"
)

func TestNonExistingUserShouldFail(t *testing.T) {
	repo := fk.NewUserRepo()
	itr := New(&repo, &fk.Tokenizer{})
	p := &FakePresenter{}
	itr.Execute(t.Context(), "user", p)
	assert.True(t, p.GotNotFoundErr)
}

func TestRenewAccessToken(t *testing.T) {
	newToken := "new-token"
	user := usr.NewUser("user")
	repo := fk.NewUserRepo()
	repo.Create(user.ToBase())
	tz := fk.Tokenizer{GenerateToken: newToken}
	itr := New(&repo, &tz)
	p := &FakePresenter{}
	itr.Execute(t.Context(), user.Id, p)
	assert.Equal(t, newToken, p.Got.PersonalAccessToken)
	r, _ := repo.Find(user.Id)
	assert.Equal(t, tz.Hash(newToken), r.HashPAT)
}
