package sqlite

import (
	anr "github.com/lejeunel/vignette/adapters/db/sqlite/annotation"
	imr "github.com/lejeunel/vignette/adapters/db/sqlite/image"
	lbr "github.com/lejeunel/vignette/adapters/db/sqlite/label"
	prr "github.com/lejeunel/vignette/adapters/db/sqlite/profile"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	ims "github.com/lejeunel/vignette/modules/image-store"
	an "github.com/lejeunel/vignette/use-cases/annotate"
	addbox "github.com/lejeunel/vignette/use-cases/annotate/add-bbox"
	addpoly "github.com/lejeunel/vignette/use-cases/annotate/add-polygon"
	addlbl "github.com/lejeunel/vignette/use-cases/annotate/assign-label"
	updbox "github.com/lejeunel/vignette/use-cases/annotate/modify-bbox"
	updpoly "github.com/lejeunel/vignette/use-cases/annotate/modify-polygon"
	pick "github.com/lejeunel/vignette/use-cases/annotate/pick-label"
	remano "github.com/lejeunel/vignette/use-cases/annotate/remove"
	updlbl "github.com/lejeunel/vignette/use-cases/annotate/update-label"
)

func NewAnnotationInteractors(ims ims.ImageStore,
	imr imr.ImageRepo,
	lbr lbr.LabelRepo,
	prr prr.ProfileRepo,
	anr anr.AnnotationRepo,
	auth auth.Interface,
) an.Interactors {
	return an.Interactors{
		AddPolygon:    addpoly.New(ims, anr, lbr, addpoly.WithAuth(auth)),
		UpdatePolygon: updpoly.New(anr, lbr, updpoly.WithAuth(auth)),
		AddBox:        addbox.New(ims, anr, lbr, addbox.WithAuth(auth)),
		UpdateBox:     updbox.New(anr, lbr, updbox.WithAuth(auth)),
		Delete:        remano.New(anr, remano.WithAuth(auth)),
		UpdateLabel:   updlbl.New(anr, lbr, updlbl.WithAuth(auth)),
		AddImageLabel: addlbl.New(anr, lbr, ims, addlbl.WithAuth(auth)),
		PickLabel:     pick.New(lbr, prr),
	}
}
