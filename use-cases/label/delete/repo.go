package delete

type LabelRepo interface {
	Exists(string) (bool, error)
	Delete(string) error
}

type AnnotationRepo interface {
	LabelIsUsed(string) (*bool, error)
}
