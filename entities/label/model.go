package label

type LabelName = string

type Label struct {
	Id          LabelId
	Name        LabelName
	Description *string
}

func NewLabel(name string, opts ...Option) Label {
	l := &Label{Id: NewLabelId(), Name: name}
	for _, opt := range opts {
		opt(l)
	}
	return *l
}

type Option func(*Label)

func WithDescription(d string) Option {
	return func(l *Label) {
		l.Description = &d
	}
}

type UpdatableModel struct {
	Name           string
	NewDescription string
}
