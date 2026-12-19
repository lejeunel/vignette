package log

import (
	"github.com/lejeunel/vignette/use-cases/log/find"
	"github.com/lejeunel/vignette/use-cases/log/list"
)

type Interactors struct {
	ListTasks list.Interactor
	FindTask  find.Interactor
}
