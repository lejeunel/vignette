package create

import (
	g "github.com/lejeunel/vignette/entities/group"
)

type Repo interface {
	Create(g.Group) error
	Exists(string) (*bool, error)
}
