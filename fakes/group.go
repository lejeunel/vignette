package fake

import (
	grp "github.com/lejeunel/vignette/entities/group"
	e "github.com/lejeunel/vignette/shared/errors"
)

type GroupRepo struct {
	ErrOnGetGroupOfCollection error
	ErrOnExists               error
	ErrOnFind                 error
	ErrOnList                 error
	ErrOnUpdate               error
	Groups                    []grp.Group
}

func (r *GroupRepo) Find(name string) (*grp.Group, error) {
	if r.ErrOnFind != nil {
		return nil, r.ErrOnFind
	}
	for _, g := range r.Groups {
		if g.Name == name {
			return &g, nil
		}
	}

	return nil, e.ErrNotFound
}

func (r *GroupRepo) Create(group grp.Group) error {
	r.Groups = append(r.Groups, group)
	return nil
}

func (r *GroupRepo) Exists(name string) (*bool, error) {
	if r.ErrOnExists != nil {
		return nil, r.ErrOnExists
	}
	exists := false
	for _, g := range r.Groups {
		if g.Name == name {
			exists = true
			return &exists, nil
		}
	}
	return &exists, nil
}

func (r *GroupRepo) List() ([]grp.Group, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}

	return r.Groups, nil
}

func (r *GroupRepo) Update(m grp.UpdateModel) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	for i, g := range r.Groups {
		if g.Name == m.Name {
			r.Groups[i].Name = m.NewName
			r.Groups[i].Description = m.NewDescription
		}
	}
	return nil
}
