package annotate

import (
	auth "github.com/lejeunel/vignette/modules/authorizer"
	addbox "github.com/lejeunel/vignette/use-cases/annotate/add-bbox"
	addpoly "github.com/lejeunel/vignette/use-cases/annotate/add-polygon"
	addlbl "github.com/lejeunel/vignette/use-cases/annotate/assign-label"
	updbox "github.com/lejeunel/vignette/use-cases/annotate/modify-bbox"
	updpoly "github.com/lejeunel/vignette/use-cases/annotate/modify-polygon"
	pick "github.com/lejeunel/vignette/use-cases/annotate/pick-label"
	"github.com/lejeunel/vignette/use-cases/annotate/remove"
	updlbl "github.com/lejeunel/vignette/use-cases/annotate/update-label"
)

type Interactors struct {
	AddBox        addbox.Interactor
	UpdateBox     updbox.Interactor
	AddPolygon    addpoly.Interactor
	UpdatePolygon updpoly.Interactor
	Delete        remove.Interactor
	UpdateLabel   updlbl.Interactor
	AddImageLabel addlbl.Interactor
	PickLabel     pick.Interactor
	Authorizer    auth.Authorizer
}
