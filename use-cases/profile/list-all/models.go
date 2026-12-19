package list

import (
	pr "github.com/lejeunel/vignette/entities/profile"
	"github.com/lejeunel/vignette/shared/pagination"
)

type Response struct {
	Profiles   []pr.Profile
	Pagination pagination.Pagination
}
