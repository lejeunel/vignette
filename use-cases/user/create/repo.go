package create

import (
	usr "github.com/lejeunel/vignette/entities/user"
)

type UserRepo interface {
	Create(usr.BaseUser) error
	Exists(string) (bool, error)
}

type GroupRepo interface {
	Exists(string) (*bool, error)
}

type RoleRepo interface {
	Exists(string) (*bool, error)
}
