package update

import (
	pr "github.com/lejeunel/vignette/entities/profile"
)

type OutputPort interface {
	SuccessUpdateProfile(pr.Profile)
	Error(error)
}
