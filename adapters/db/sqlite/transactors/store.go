package uow

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	an "github.com/lejeunel/vignette/adapters/db/sqlite/annotation"
	clc "github.com/lejeunel/vignette/adapters/db/sqlite/collection"
	im "github.com/lejeunel/vignette/adapters/db/sqlite/image"
	lbl "github.com/lejeunel/vignette/adapters/db/sqlite/label"
	m "github.com/lejeunel/vignette/adapters/db/sqlite/metadata"
	s "github.com/lejeunel/vignette/modules/image-store"
	qu "github.com/lejeunel/vignette/modules/query"
	e "github.com/lejeunel/vignette/shared/errors"
)

type StoreTransactor struct {
	db *sqlx.DB
	qu.FilterSQLizer
	im.OrderStrParser
}

func NewStoreTransactor(
	db *sqlx.DB,
	fp qu.FilterSQLizer,
	op im.OrderStrParser,
) *StoreTransactor {
	return &StoreTransactor{db, fp, op}
}

func (u *StoreTransactor) RunInTx(
	fn func(s.Repos) error,
) error {
	tx, err := u.db.Beginx()
	if err != nil {
		return fmt.Errorf("beginning transaction: %v: %w", err, e.ErrInternal)
	}
	defer tx.Rollback()

	stores := s.Repos{
		ImageRepo:      im.NewImageRepo(tx, u.FilterSQLizer, u.OrderStrParser),
		CollectionRepo: clc.NewCollectionRepo(tx),
		AnnotationRepo: an.NewAnnotationRepo(tx),
		MetaRepo:       m.NewMetaRepo(tx),
		LabelRepo:      lbl.NewLabelRepo(tx),
	}

	if err := fn(stores); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing transaction: %v: %w", err, e.ErrInternal)
	}
	return nil
}
