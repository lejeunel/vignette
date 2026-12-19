package create

import (
	lbl "github.com/lejeunel/vignette/entities/label"
	pr "github.com/lejeunel/vignette/entities/profile"
)

type ProfileRepo interface {
	Create(pr.Profile) error
	Exists(pr.ProfileName) (*bool, error)
}

type LabelRepo interface {
	Exists(lbl.LabelName) (bool, error)
}

type GroupRepo interface {
	Exists(string) (*bool, error)
}
