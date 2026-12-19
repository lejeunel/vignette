package find

import (
	u "github.com/lejeunel/vignette/entities/user"
)

type OutputPort interface {
	SuccessFindUser(u.User)
	Error(error)
}
