package add_bbox

import (
	"context"
	"fmt"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
	sauth "github.com/lejeunel/vignette/modules/authorizer"
	"github.com/lejeunel/vignette/use-cases/annotate/auth"
)

type Interface interface {
	Execute(context.Context, Request, OutputPort)
}
type ImageStore interface {
	Find(im.ImageId, clc.CollectionName) (*im.Image, error)
}

type Interactor struct {
	ImageStore
	Repo
	LabelRepo
	auth.Auth
	clockwork.Clock
}

func New(imageStore ImageStore, repo Repo, labelRepo LabelRepo, opts ...Option) Interactor {
	i := &Interactor{
		Repo:       repo,
		LabelRepo:  labelRepo,
		ImageStore: imageStore,
		Clock:      clockwork.NewRealClock(),
		Auth:       sauth.NewVoidAuth(),
	}
	for _, opt := range opts {
		opt(i)
	}
	return *i
}

type Option func(*Interactor)

func WithAuth(a auth.Auth) Option {
	return func(i *Interactor) {
		i.Auth = a
	}
}

func WithClock(c clockwork.Clock) Option {
	return func(i *Interactor) {
		i.Clock = c
	}
}

func (i Interactor) Execute(ctx context.Context, r Request, out OutputPort) {
	errCtx := "adding bounding box"
	imageId, err := im.NewImageIdFromString(r.ImageId)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	image, err := i.findImage(imageId, r.Collection)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	if err := i.Auth.Annotate(ctx, image.Collection.Group); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	label, err := i.findLabel(r.Label)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	box := a.NewBoundingBox(a.NewAnnotationId(), r.Xc, r.Yc, r.Width, r.Height, *label,
		a.WithAngle(r.Angle))

	if err := i.validateBox(image, box); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	if err := i.addBox(ctx, image, box); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	out.SuccessAddBox(Response{box.Id})
}

func (i Interactor) addBox(ctx context.Context, image *im.Image, box a.BoundingBox) error {
	var userId *u.UserId

	user := u.IdentityFromContext(ctx)
	if user != nil {
		userId = &user.Id
	}
	now := i.Clock.Now()
	box.Time = &now
	box.Author = userId
	if err := i.Repo.AddBoundingBox(
		image.Id,
		image.Collection.Name,
		box,
	); err != nil {
		return err
	}
	return nil
}

func (i Interactor) validateBox(image *im.Image, box a.BoundingBox) error {
	if err := image.AddBoundingBox(box); err != nil {
		return err
	}
	return nil
}

func (i Interactor) findLabel(name string) (*lbl.Label, error) {
	label, err := i.LabelRepo.FindLabel(name)
	if err != nil {
		return nil, err
	}
	return label, nil
}

func (i Interactor) findImage(imageId im.ImageId, collectionName string) (*im.Image, error) {
	image, err := i.ImageStore.Find(imageId, collectionName)
	if err != nil {
		return nil, err
	}
	return image, nil
}
