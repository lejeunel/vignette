package find

import (
	t "github.com/lejeunel/vignette/entities/task"
)

type TaskFinder interface {
	FindTask(t.TaskId) (*t.Task, error)
}
