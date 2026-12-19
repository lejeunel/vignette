package update

import (
	lbl "github.com/lejeunel/vignette/entities/label"
)

type Request struct {
	Name           string
	NewName        string
	NewDescription *string
	NewGroup       *string
	NewLabels      []lbl.LabelName
}
