package update

import (
	grp "github.com/lejeunel/vignette/entities/group"
)

type Repo interface {
	Update(grp.UpdateModel) error
	Exists(string) (*bool, error)
}
