package create

import (
	pr "github.com/lejeunel/vignette/entities/profile"
)

type OutputPort interface {
	SuccessCreateProfile(pr.Profile)
	Error(error)
}
