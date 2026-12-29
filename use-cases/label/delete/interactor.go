package delete

import (
	"context"
	"fmt"

	auth "github.com/lejeunel/vignette/modules/authorizer"
	e "github.com/lejeunel/vignette/shared/errors"
)

type Interactor struct {
	LabelRepo
	AnnotationRepo
	Auth
}

func (i *Interactor) Execute(ctx context.Context, name string, out OutputPort) {
	errCtx := "deleting label"
	if err := i.Auth.DeleteLabel(ctx); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	if err := i.isUsed(name); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	if err := i.exists(name); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}

	if err := i.LabelRepo.Delete(name); err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	out.SuccessDeleteLabel(name)
}

func (i *Interactor) exists(name string) error {
	errCtx := fmt.Errorf("checking whether label with name %v exists", name)
	exists, err := i.LabelRepo.Exists(name)
	if err != nil {
		return fmt.Errorf("%w: %v: %w", errCtx, err, e.ErrInternal)
	}
	if !exists {
		return fmt.Errorf("%w: %v: %w", errCtx, err, e.ErrNotFound)
	}
	return nil
}

func (i *Interactor) isUsed(name string) error {
	errCtx := fmt.Errorf("checking whether label with name %v is used", name)
	isUsed, err := i.AnnotationRepo.LabelIsUsed(name)
	if err != nil {
		return fmt.Errorf("%w: %w", errCtx, e.ErrInternal)
	}
	if *isUsed {
		return fmt.Errorf("%w: %w", errCtx, e.ErrDependency)
	}
	return nil
}

type Option func(*Interactor)

func WithAuth(a Auth) Option {
	return func(i *Interactor) {
		i.Auth = a
	}
}

func New(lr LabelRepo, ar AnnotationRepo, opts ...Option) *Interactor {
	i := &Interactor{
		LabelRepo:      lr,
		AnnotationRepo: ar,
		Auth:           auth.NewVoidAuth(),
	}
	for _, opt := range opts {
		opt(i)
	}
	return i
}
