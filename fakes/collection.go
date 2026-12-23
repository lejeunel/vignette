package fake

import (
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
	IsPopulated_    bool
	GotUpdateModel  clc.UpdateModel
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

func (r *CollectionRepo) Delete(string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	return nil
}

func (r *CollectionRepo) IsPopulated(c string) (*bool, error) {
	res := true
	if r.IsPopulated_ {
		return &res, nil
	}
	res = false
	return &res, nil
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
	r.GotUpdateModel = m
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
