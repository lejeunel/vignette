package fake

import (
	"slices"

	clc "github.com/lejeunel/vignette/entities/collection"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
)

type CollectionRepo struct {
	ErrOnCreate     error
	ErrOnExists     error
	ErrOnFind       error
	ErrOnDelete     error
	ErrOnCount      error
	ErrOnList       error
	ErrOnUpdate     error
	ErrOnGetGroup   error
	ErrOnGetProfile error
	Collections     []clc.Collection
}

func (r *CollectionRepo) Create(c clc.Collection) error {
	if r.ErrOnCreate != nil {
		return r.ErrOnCreate
	}

	r.Collections = append(r.Collections, c)
	return nil
}

func (r *CollectionRepo) Exists(name string) (bool, error) {
	if r.ErrOnExists != nil {
		return false, r.ErrOnExists
	}
	for _, c := range r.Collections {
		if c.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func (r *CollectionRepo) Find(name string) (*clc.Collection, error) {
	if r.ErrOnFind != nil {
		return nil, r.ErrOnFind
	}

	for _, c := range r.Collections {
		if c.Name == name {
			return &c, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *CollectionRepo) Delete(name string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	r.Collections = slices.DeleteFunc(r.Collections, func(c clc.Collection) bool {
		return c.Name == name
	})

	return nil
}

func (r *CollectionRepo) Count() (*int64, error) {
	if r.ErrOnCount != nil {
		return nil, r.ErrOnCount
	}
	res := int64(len(r.Collections))
	return &res, nil
}

func (r *CollectionRepo) List(req pa.PaginationParams) (*[]clc.Collection, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}

	result := []clc.Collection{}
	for i := range len(r.Collections) {
		if i == req.PageSize {
			break
		}
		result = append(result, r.Collections[i])
	}
	return &result, nil
}

func (r *CollectionRepo) Update(m clc.UpdateModel) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	for i, c := range r.Collections {
		if c.Name == m.Name {
			r.Collections[i].Name = m.NewName
		}
		if m.NewDescription != nil {
			r.Collections[i].Description = m.NewDescription
		}
		if m.NewGroup != nil {
			r.Collections[i].Group = m.NewGroup
		}
		if m.NewProfile != nil {
			r.Collections[i].Profile = m.NewProfile
		}

	}
	return nil
}

func (r *CollectionRepo) GetGroup(name string) (*string, error) {
	if r.ErrOnGetGroup != nil {
		return nil, r.ErrOnGetGroup
	}
	for _, c := range r.Collections {
		if c.Name == name {
			return c.Group, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *CollectionRepo) GetProfile(name string) (*string, error) {
	if r.ErrOnGetProfile != nil {
		return nil, r.ErrOnGetProfile
	}
	for _, c := range r.Collections {
		if c.Name == name {
			return c.Profile, nil
		}
	}
	return nil, e.ErrNotFound
}
