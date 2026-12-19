package list

import (
	t "github.com/lejeunel/vignette/entities/task"
	"github.com/lejeunel/vignette/shared/pagination"
)

type Response struct {
	Tasks      []t.Task
	Pagination pagination.Pagination
}
