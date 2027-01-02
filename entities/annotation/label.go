package annotation

import (
	"time"

	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

func NewImageLabel(label lbl.Label) ImageLabel {
	return ImageLabel{Id: NewAnnotationId(), Label: label}
}

type ImageLabel struct {
	Id     AnnotationId
	Label  lbl.Label
	Author *u.UserId
	Time   *time.Time
}

func (l *ImageLabel) SetAuthor(a u.UserId) *ImageLabel {
	l.Author = &a
	return l
}

func (l *ImageLabel) SetTime(t time.Time) *ImageLabel {
	l.Time = &t
	return l
}
