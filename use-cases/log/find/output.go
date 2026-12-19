package find

import (
	t "github.com/lejeunel/vignette/entities/task"
)

type OutputPort interface {
	SuccessFindTask(t.Task)
	Error(error)
}
