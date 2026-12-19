package delete

import (
	pr "github.com/lejeunel/vignette/entities/profile"
)

type Repo interface {
	Delete(string) error
	IsUsed(string) (*bool, error)
	Find(string) (*pr.Profile, error)
}
