package find

import (
	l "github.com/lejeunel/vignette/entities/label"
)

type Repo interface {
	FindLabel(string) (*l.Label, error)
}
