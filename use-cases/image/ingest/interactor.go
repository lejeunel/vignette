package ingest

import (
	"context"
	"fmt"

	clc "github.com/lejeunel/vignette/entities/collection"
	u "github.com/lejeunel/vignette/entities/user"
	auth "github.com/lejeunel/vignette/modules/authorizer"
	ing "github.com/lejeunel/vignette/modules/image-store"
	e "github.com/lejeunel/vignette/shared/errors"
)

type Ingester interface {
	Ingest(ing.IngestRequest) (*ing.IngestResponse, error)
}

type Interactor struct {
	Ingester
	Auth
	CollectionRepo
}
type Option func(*Interactor)

func WithAuth(a Auth) Option {
	return func(i *Interactor) {
		i.Auth = a
	}
}

func New(ingester Ingester, repo CollectionRepo, opts ...Option) *Interactor {
	i := &Interactor{
		Ingester:       ingester,
		CollectionRepo: repo,
		Auth:           auth.NewVoidAuth(),
	}
	for _, opt := range opts {
		opt(i)
	}
	return i
}

func (i Interactor) Execute(ctx context.Context, r ing.IngestRequest, out OutputPort) {
	errCtx := fmt.Errorf("ingesting image")
	collection, err := i.findCollectionByName(r.Collection)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	if err := i.Auth.IngestImage(ctx, collection.Group); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	user := u.IdentityFromContext(ctx)
	if user == nil {
		out.Error(
			fmt.Errorf(
				"%w: extracting user identity failed from context: %w",
				errCtx,
				e.ErrAuthentication,
			),
		)
		return
	}
	response, err := i.Ingester.Ingest(ing.IngestRequest{
		UserId: user.Id, Collection: collection.Name, Labels: r.Labels,
		BoundingBoxes: r.BoundingBoxes, Polygons: r.Polygons, Meta: r.Meta,
		Reader: r.Reader,
	})
	if err != nil {
		out.Error(fmt.Errorf("%w: %w", errCtx, err))
		return
	}

	out.SuccessIngestImage(*response)
}

func (i Interactor) findCollectionByName(name string) (*clc.Collection, error) {
	collection, err := i.CollectionRepo.Find(name)
	baseErr := fmt.Errorf("finding collection with name %v", name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", baseErr, err)
	}
	return collection, nil
}
