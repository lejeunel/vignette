package find

import (
	pr "github.com/lejeunel/vignette/entities/profile"
)

type OutputPort interface {
	Error(error)
	SuccessFindProfile(pr.Profile)
}
