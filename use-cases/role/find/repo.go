package find

import (
	rl "github.com/lejeunel/vignette/entities/role"
)

type Repo interface {
	Find(string) (*rl.Role, error)
}
