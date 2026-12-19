package delete

import (
	t "github.com/lejeunel/vignette/entities/task"
	u "github.com/lejeunel/vignette/entities/user"
)

type Response struct {
	Id     t.TaskId
	Issuer u.UserId
	Type   t.TaskType
}
