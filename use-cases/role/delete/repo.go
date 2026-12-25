package delete

type RoleRepo interface {
	Delete(string) error
	Exists(string) (*bool, error)
}

type UserRepo interface {
	RoleIsUsed(string) (*bool, error)
}
