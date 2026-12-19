package create

import (
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Request struct {
	Name        string
	Description *string
}

type CreateModel struct {
	Id          lbl.LabelId
	Name        string
	Description string
}
