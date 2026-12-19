package delete

import (
	u "github.com/lejeunel/vignette/entities/user"
)

type OutputPort interface {
	Error(error)
	SuccessDeleteUser(u.UserId)
}
