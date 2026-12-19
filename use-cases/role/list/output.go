package list

import (
	r "github.com/lejeunel/vignette/entities/role"
)

type OutputPort interface {
	SuccessListRoles([]r.Role)
	Error(error)
}
