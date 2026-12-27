package fake

import (
	lbl "github.com/lejeunel/vignette/entities/label"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type LabelRepo struct {
	ErrOnFind   error
	ErrOnCreate error
	ErrOnDelete error
	ErrOnIsUsed error
	ErrOnExists error
	ErrOnFetch  error
	ErrOnList   error
	ErrOnUpdate error
	ErrOnCount  error
	Labels      []lbl.Label
	IsUsed_     bool
}

func (r *LabelRepo) FindLabel(name string) (*lbl.Label, error) {
	if r.ErrOnFind != nil {
		return nil, r.ErrOnFind
	}
	for _, label := range r.Labels {
		if label.Name == name {
			return &label, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *LabelRepo) Create(l lbl.Label) error {
	if r.ErrOnCreate != nil {
		return r.ErrOnCreate
	}
	r.Labels = append(r.Labels, l)
	return nil
}

func (r *LabelRepo) Exists(name string) (bool, error) {
	if r.ErrOnExists != nil {
		return false, r.ErrOnExists
	}
	for _, l := range r.Labels {
		if l.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func (r *LabelRepo) Delete(string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	return nil
}

func (r *LabelRepo) IsUsed(n string) (*bool, error) {
	res := true
	if r.ErrOnIsUsed != nil {
		return nil, r.ErrOnIsUsed
	}
	if r.IsUsed_ {
		return &res, nil
	}
	res = false
	return &res, nil
}

func (r *LabelRepo) Count() (int64, error) {
	if r.ErrOnCount != nil {
		return 0, r.ErrOnCount
	}
	return int64(len(r.Labels)), nil
}

func (r *LabelRepo) FetchAll() ([]string, error) {
	if r.ErrOnFetch != nil {
		return nil, r.ErrOnFetch
	}
	var names []string
	for _, l := range r.Labels {
		names = append(names, l.Name)
	}
	return names, nil
}

func (r *LabelRepo) List(req pag.PaginationParams) (*[]lbl.Label, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}

	result := []lbl.Label{}
	for range req.PageSize {
		l := lbl.NewLabel(lbl.NewLabelId(), "a-label")
		result = append(result, l)
	}
	return &result, nil
}

func (r *LabelRepo) Update(m lbl.UpdatableModel) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	for i, l := range r.Labels {
		if l.Name == m.Name {
			r.Labels[i].Description = &m.NewDescription
		}
	}
	return nil
}
