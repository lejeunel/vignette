package find

import (
	clc "github.com/lejeunel/vignette/entities/collection"
)

type Repo interface {
	Find(string) (*clc.Collection, error)
}
