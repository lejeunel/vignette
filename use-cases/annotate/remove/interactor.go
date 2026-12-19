package remove

import (
	"context"
	"fmt"

	a "github.com/lejeunel/vignette/entities/annotation"
	sauth "github.com/lejeunel/vignette/modules/authorizer"
	e "github.com/lejeunel/vignette/shared/errors"
	"github.com/lejeunel/vignette/use-cases/annotate/auth"
)

type Interface interface {
	Execute(context.Context, string, OutputPort)
}

type Interactor struct {
	Repo
	auth.Auth
}

type Option func(*Interactor)

func WithAuth(a auth.Auth) Option {
	return func(i *Interactor) {
		i.Auth = a
	}
}

func New(repo Repo, opts ...Option) Interactor {
	i := &Interactor{
		Repo: repo,
		Auth: sauth.NewVoidAuth(),
	}
	for _, opt := range opts {
		opt(i)
	}
	return *i
}

func (i Interactor) Execute(ctx context.Context, id string, out OutputPort) {
	errCtx := "removing annotation"
	idParsed, err := a.NewAnnotationIdFromString(id)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	group, err := i.Repo.GroupOfAnnotation(*idParsed)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	if err := i.Auth.Annotate(ctx, group); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	exists, err := i.Repo.Exists(*idParsed)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	if !*exists {
		out.Error(fmt.Errorf("%v: %w", errCtx, e.ErrNotFound))
		return
	}

	if err := i.Repo.RemoveAnnotation(*idParsed); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	out.SuccessDeleteAnnotation(id)
}
