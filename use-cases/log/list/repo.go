package list

import (
	t "github.com/lejeunel/vignette/entities/task"
	u "github.com/lejeunel/vignette/entities/user"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type TaskLogger interface {
	ListUserTasks(user u.UserId, p pa.PaginationParams) ([]t.Task, error)
	Count(user u.UserId) (*int64, error)
}
