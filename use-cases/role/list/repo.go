package list

import (
	rl "github.com/lejeunel/vignette/entities/role"
)

type Repo interface {
	List() ([]rl.Role, error)
}
