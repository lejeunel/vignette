package list

import (
	u "github.com/lejeunel/vignette/entities/user"
	"github.com/lejeunel/vignette/shared/pagination"
)

type Response struct {
	Users      []u.User
	Pagination pagination.Pagination
}
