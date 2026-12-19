package annotator

type AnnotatorAction int

const (
	AddImageLabelAction AnnotatorAction = iota
)

func (a AnnotatorAction) String() string {
	return []string{"Annotation.Annotator.imageLabelMode(); Annotation.LabelPicker.open();"}[a]
}
