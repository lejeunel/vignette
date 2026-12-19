package create

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	grp "github.com/lejeunel/vignette/entities/group"
	pr "github.com/lejeunel/vignette/entities/profile"
)

type GroupRepo interface {
	Find(string) (*grp.Group, error)
}

type CollectionRepo interface {
	Create(clc.Collection) error
	Exists(string) (bool, error)
}

type ProfileRepo interface {
	Find(pr.ProfileName) (*pr.Profile, error)
}
