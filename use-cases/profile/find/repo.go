package find

import (
	pr "github.com/lejeunel/vignette/entities/profile"
)

type Repo interface {
	Find(pr.ProfileName) (*pr.Profile, error)
}
