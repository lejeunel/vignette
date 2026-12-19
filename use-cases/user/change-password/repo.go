package change_password

import (
	usr "github.com/lejeunel/vignette/entities/user"
)

type Repo interface {
	FindResetPasswordState([]byte) (*usr.ForgotPasswordState, error)
	UpdatePassword(usr.UserId, []byte) error
	Find(usr.UserId) (*usr.BaseUser, error)
}
