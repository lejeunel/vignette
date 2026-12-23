package fake

import (
	"slices"
	"time"

	rl "github.com/lejeunel/vignette/entities/role"
	usr "github.com/lejeunel/vignette/entities/user"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type UserRepo struct {
	ErrOnFind                      error
	ErrOnCreate                    error
	ErrOnUpdatePassword            error
	ErrOnDelete                    error
	ErrOnAddForgottenPasswordState error
	ErrOnCount                     error
	ErrOnList                      error
	ErrOnSetAccessTokenHash        error
	ErrOnSetAdmin                  error
	ErrOnSetGroups                 error
	ErrOnSetRoles                  error
	Users                          []usr.BaseUser
	ForgotPasswordStates           map[string]usr.ForgotPasswordState
	GotNewGroup                    *string
	GotNewRole                     *string
	GotExpiresAt                   time.Time
	GotSetAdmin                    bool
	GotUnassignedRole              string
	SetGroups_                     []string
	SetRoles_                      []string
	SetGroupsToUser                usr.UserId
	SetRolesToUser                 usr.UserId
}

func (r *UserRepo) Find(id string) (*usr.BaseUser, error) {
	if r.ErrOnFind != nil {
		return nil, r.ErrOnFind
	}
	for _, u := range r.Users {
		if u.Id == id {
			return &u, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *UserRepo) FindResetPasswordState(hash []byte) (*usr.ForgotPasswordState, error) {
	for h, s := range r.ForgotPasswordStates {
		if h == string(hash) {
			return &s, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *UserRepo) UpdatePassword(id usr.UserId, hash []byte) error {
	if r.ErrOnUpdatePassword != nil {
		return r.ErrOnUpdatePassword
	}
	didUpdate := false
	for i, u := range r.Users {
		if u.Id == id {
			r.Users[i].HashPassword = hash
			didUpdate = true
			break
		}
	}
	if !didUpdate {
		return e.ErrNotFound
	}
	return nil
}

func (r *UserRepo) Create(u usr.BaseUser) error {
	if r.ErrOnCreate != nil {
		return r.ErrOnCreate
	}
	r.Users = append(r.Users, u)
	return nil
}

func (r *UserRepo) Exists(id string) (bool, error) {
	for _, u := range r.Users {
		if u.Id == id {
			return true, nil
		}
	}
	return false, nil
}

func (r *UserRepo) Delete(id string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	for i, u := range r.Users {
		if u.Id == id {
			r.Users = append(r.Users[:i], r.Users[i+1:]...)
			break
		}
	}
	return nil
}

func (r *UserRepo) DeleteForgottenPasswordTokens(id usr.UserId) error {
	for hash, state := range r.ForgotPasswordStates {
		if state.Id == id {
			delete(r.ForgotPasswordStates, hash)
			return nil
		}
	}
	return nil
}

func (r *UserRepo) AddForgottenPasswordState(hash []byte, id usr.UserId, expires time.Time) error {
	if r.ErrOnAddForgottenPasswordState != nil {
		return r.ErrOnAddForgottenPasswordState
	}
	r.ForgotPasswordStates[string(hash)] = usr.ForgotPasswordState{Id: id, ExpiresAt: &expires}
	return nil
}

func (r *UserRepo) Count() (*int64, error) {
	if r.ErrOnCount != nil {
		return nil, r.ErrOnCount
	}
	c := int64(len(r.Users))
	return &c, nil
}

func (r *UserRepo) List(req pag.PaginationParams) ([]usr.BaseUser, error) {
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}

	result := []usr.BaseUser{}
	for range req.PageSize {
		usr := usr.NewUser("the-id")
		result = append(result, usr.ToBase())
	}
	return result, nil
}

func (r *UserRepo) SetAccessTokenHash(id usr.UserId, hash []byte) error {
	if r.ErrOnSetAccessTokenHash != nil {
		return r.ErrOnSetAccessTokenHash
	}
	for i, u := range r.Users {
		if u.Id == id {
			r.Users[i].HashPAT = hash
			return nil
		}
	}
	return nil
}

func (r *UserRepo) SetAdmin(id usr.UserId, value bool) error {
	if r.ErrOnSetAdmin != nil {
		return r.ErrOnSetAdmin
	}
	r.GotSetAdmin = value
	return nil
}

func (r *UserRepo) SetGroups(id usr.UserId, groups []string) error {
	if r.ErrOnSetGroups != nil {
		return r.ErrOnSetGroups
	}
	r.SetGroups_ = groups
	r.SetGroupsToUser = id
	return nil
}

func (r *UserRepo) SetRoles(id usr.UserId, roles []string) error {
	if r.ErrOnSetRoles != nil {
		return r.ErrOnSetRoles
	}
	r.SetRoles_ = roles
	r.SetRolesToUser = id
	return nil
}

func (r *UserRepo) CountAdmins() (int64, error) {
	count := 0
	for _, u := range r.Users {
		if slices.Contains(u.Roles, rl.AdminRoleName) {
			count += 1
		}
	}
	return int64(count), nil
}

func NewUserRepo() UserRepo {
	return UserRepo{ForgotPasswordStates: make(map[string]usr.ForgotPasswordState)}
}
