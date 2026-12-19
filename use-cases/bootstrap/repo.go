package bootstrap

import (
	r "github.com/lejeunel/vignette/entities/role"
	u "github.com/lejeunel/vignette/entities/user"
)

type UserRepo interface {
	Create(u.BaseUser) error
}

type RoleRepo interface {
	Create(r.Role) error
	Exists(string) (*bool, error)
}
