package fake

import (
	"fmt"
	"maps"
	"slices"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	e "github.com/lejeunel/vignette/shared/errors"
)

type ValueValidator struct {
	Invalid bool
}

func (v *ValueValidator) Validate(value any) error {
	if v.Invalid {
		return e.ErrValidation
	}
	return nil
}

type MetaDataRepo struct {
	ErrOnAdd       error
	ErrOnKeyExists error
	ErrOnDelete    error
	ErrOnList      error
	ErrOnGet       error
	ErrOnUpdate    error
	ErrOnDeleteAll error
	Meta           map[im.BaseImage]map[string]any
}

func metaKey(n clc.CollectionName, id im.ImageId) im.BaseImage {
	return im.BaseImage{Id: id, Collection: n}
}

func (r *MetaDataRepo) Set(n clc.CollectionName, id im.ImageId, key string, value any) {
	k := metaKey(n, id)
	if r.Meta[k] == nil {
		r.Meta[k] = make(map[string]any)
	}
	r.Meta[k][key] = value
}

func (r *MetaDataRepo) KeyExists(n clc.CollectionName, id im.ImageId, key string) (bool, error) {
	if r.ErrOnKeyExists != nil {
		return false, r.ErrOnKeyExists
	}
	_, ok := r.Meta[metaKey(n, id)][key]
	return ok, nil
}

func (r *MetaDataRepo) Add(n clc.CollectionName, id im.ImageId, key string, value any) error {
	if r.ErrOnAdd != nil {
		return r.ErrOnAdd
	}
	r.Set(n, id, key, value)
	return nil
}

func (r *MetaDataRepo) Delete(n clc.CollectionName, id im.ImageId, key string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	entry, ok := r.Meta[metaKey(n, id)]
	if !ok {
		return fmt.Errorf("no rows affected: %w", e.ErrValidation)
	}
	delete(entry, key)
	return nil
}

func (r *MetaDataRepo) DeleteAll(n clc.CollectionName, id im.ImageId) error {
	if r.ErrOnDeleteAll != nil {
		return r.ErrOnDeleteAll
	}
	delete(r.Meta, metaKey(n, id))
	return nil
}

func (r *MetaDataRepo) List(n clc.CollectionName, id im.ImageId) ([]m.MetaData, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	entry := r.Meta[metaKey(n, id)]
	result := []m.MetaData{}
	for _, key := range slices.Sorted(maps.Keys(entry)) {
		result = append(result, m.MetaData{Key: key, Value: entry[key]})
	}
	return result, nil
}

func (r *MetaDataRepo) GetValue(n clc.CollectionName, id im.ImageId, key string) (*any, error) {
	if r.ErrOnGet != nil {
		return nil, r.ErrOnGet
	}
	value, ok := r.Meta[metaKey(n, id)][key]
	if !ok {
		return nil, e.ErrNotFound
	}
	return &value, nil
}

func (r *MetaDataRepo) UpdateValue(
	n clc.CollectionName,
	id im.ImageId,
	key string,
	value any,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	entry, ok := r.Meta[metaKey(n, id)]
	if !ok {
		return fmt.Errorf("no rows affected: %w", e.ErrValidation)
	}
	entry[key] = value
	return nil
}

func NewMetaDataRepo() MetaDataRepo {
	return MetaDataRepo{Meta: make(map[im.BaseImage]map[string]any)}
}
