package create

import (
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Repo interface {
	Create(lbl.Label) error
	Exists(string) (bool, error)
}
