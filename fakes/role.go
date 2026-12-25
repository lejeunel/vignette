package fake

import (
	rl "github.com/lejeunel/vignette/entities/role"
	e "github.com/lejeunel/vignette/shared/errors"
)

type RoleRepo struct {
	ErrOnCreate error
	ErrOnDelete error
	ErrOnFind   error
	ErrOnList   error
	ErrOnExists error
	ErrOnUpdate error
	Roles       []rl.Role
}

func (r *RoleRepo) Create(role rl.Role) error {
	if r.ErrOnCreate != nil {
		return r.ErrOnCreate
	}

	r.Roles = append(r.Roles, role)
	return nil
}

func (r *RoleRepo) Exists(name string) (*bool, error) {
	if r.ErrOnExists != nil {
		return nil, r.ErrOnExists
	}

	exist := true
	for _, r := range r.Roles {
		if r.Name == name {
			return &exist, nil
		}
	}
	exist = false
	return &exist, nil
}

func (r *RoleRepo) Delete(string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	return nil
}

func (r *RoleRepo) Find(name string) (*rl.Role, error) {
	if r.ErrOnFind != nil {
		return nil, r.ErrOnFind
	}
	for _, r := range r.Roles {
		if r.Name == name {
			return &r, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *RoleRepo) List() ([]rl.Role, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}

	return r.Roles, nil
}

func (r *RoleRepo) Update(m rl.UpdatableModel) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	for i, rl := range r.Roles {
		if rl.Name == m.Name {
			r.Roles[i].Name = m.NewName
			if m.NewDescription != nil {
				r.Roles[i].Description = m.NewDescription
			}
			r.Roles[i].Methods = m.NewMethods
		}
	}
	return nil
}
