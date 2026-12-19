package find

import (
	grp "github.com/lejeunel/vignette/entities/group"
)

type Repo interface {
	Find(string) (*grp.Group, error)
}
