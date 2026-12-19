package list

import (
	grp "github.com/lejeunel/vignette/entities/group"
)

type Repo interface {
	List() ([]grp.Group, error)
}
