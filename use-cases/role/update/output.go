package update

import (
	rl "github.com/lejeunel/vignette/entities/role"
)

type OutputPort interface {
	SuccessUpdateRole(rl.Role)
	Error(error)
}
