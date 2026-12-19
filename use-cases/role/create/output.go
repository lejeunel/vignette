package create

import (
	rl "github.com/lejeunel/vignette/entities/role"
)

type OutputPort interface {
	SuccessCreateRole(rl.Role)
	Error(error)
}
