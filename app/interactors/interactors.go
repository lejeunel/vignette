package interactors

import (
	an "github.com/lejeunel/vignette/use-cases/annotate"
	bst "github.com/lejeunel/vignette/use-cases/bootstrap"
	clc "github.com/lejeunel/vignette/use-cases/collection"
	grp "github.com/lejeunel/vignette/use-cases/group"
	im "github.com/lejeunel/vignette/use-cases/image"
	lbl "github.com/lejeunel/vignette/use-cases/label"
	lg "github.com/lejeunel/vignette/use-cases/log"
	md "github.com/lejeunel/vignette/use-cases/metadata"
	pr "github.com/lejeunel/vignette/use-cases/profile"
	rl "github.com/lejeunel/vignette/use-cases/role"
	usr "github.com/lejeunel/vignette/use-cases/user"
)

type Interactors struct {
	Label      lbl.Interactors
	Collection clc.Interactors
	Image      im.Interactors
	Annotation an.Interactors
	Group      grp.Interactors
	Role       rl.Interactors
	User       usr.Interactors
	Bootstrap  bst.Interactor
	Metadata   md.Interactors
	Log        lg.Interactors
	Profile    pr.Interactors
}
