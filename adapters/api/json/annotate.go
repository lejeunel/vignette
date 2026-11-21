package json

import (
	"log/slog"
	"net/http"

	"github.com/lejeunel/go-image-annotator/adapters/api/models"
	an "github.com/lejeunel/go-image-annotator/entities/annotation"
	s "github.com/lejeunel/go-image-annotator/shared"
	addbox "github.com/lejeunel/go-image-annotator/use-cases/annotate/add-bbox"
	addply "github.com/lejeunel/go-image-annotator/use-cases/annotate/add-polygon"
	addlbl "github.com/lejeunel/go-image-annotator/use-cases/annotate/assign-label"
	updlbl "github.com/lejeunel/go-image-annotator/use-cases/annotate/update-label"
)

type AnnotationPresenter struct {
	Writer http.ResponseWriter
	ErrorPresenter
}

func (p AnnotationPresenter) SuccessAddBox(r addbox.Response) {
	p.writeAnnotationIdWith201(r.Id)
}

func (p AnnotationPresenter) SuccessAddPolygon(r addply.Response) {
	p.writeAnnotationIdWith201(r.Id)
}

func (p AnnotationPresenter) SuccessAddLabel(r addlbl.Response) {
	p.writeAnnotationIdWith201(r.Id)
}

func (p AnnotationPresenter) writeAnnotationIdWith201(id an.AnnotationId) {
	s.WriteJSON(p.Writer, http.StatusCreated, models.AnnotationCreated{Id: id.String()})
}

func (p AnnotationPresenter) SuccessDeleteAnnotation(id string) {
	p.Writer.WriteHeader(http.StatusNoContent)
}

func (p AnnotationPresenter) SuccessUpdateLabel(r updlbl.Response) {
	p.Writer.WriteHeader(http.StatusNoContent)
}

func NewAnnotationPresenter(w http.ResponseWriter, l slog.Logger) AnnotationPresenter {
	return AnnotationPresenter{Writer: w, ErrorPresenter: NewErrPresenter(w, l)}
}
