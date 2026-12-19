package find

import (
	u "github.com/lejeunel/vignette/entities/user"
)

type UserStore interface {
	Find(u.UserId) (*u.User, error)
}
