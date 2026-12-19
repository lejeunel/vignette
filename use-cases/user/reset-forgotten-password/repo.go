package reset_forgotten_password

import (
	usr "github.com/lejeunel/vignette/entities/user"
)

type Repo interface {
	FindResetPasswordState([]byte) (*usr.ForgotPasswordState, error)
	UpdatePassword(usr.UserId, []byte) error
	DeleteForgottenPasswordTokens(usr.UserId) error
}
