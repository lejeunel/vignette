package create

import (
	rl "github.com/lejeunel/vignette/entities/role"
)

type Repo interface {
	Create(rl.Role) error
	Exists(string) (*bool, error)
}
