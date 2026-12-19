package list

import (
	lbl "github.com/lejeunel/vignette/entities/label"
	"github.com/lejeunel/vignette/shared/pagination"
)

type Response struct {
	Labels     []lbl.Label
	Pagination pagination.Pagination
}
