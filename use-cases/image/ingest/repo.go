package ingest

import (
	clc "github.com/lejeunel/vignette/entities/collection"
)

type CollectionRepo interface {
	Find(string) (*clc.Collection, error)
}
