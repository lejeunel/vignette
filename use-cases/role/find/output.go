package find

import (
	r "github.com/lejeunel/vignette/entities/role"
)

type OutputPort interface {
	Error(error)
	SuccessFindRole(r.Role)
}
