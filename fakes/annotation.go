package fake

import (
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

type AnnotationRepo struct {
	Err                       error
	ErrOnAddPoly              error
	ErrOnAddLabel             error
	ErrOnAddBoundingBox       error
	ErrOnUpdate               error
	ErrOnFindPolygons         error
	ErrOnFindBoundingBoxes    error
	ErrOnFindImageLabels      error
	ErrOnRemoveAllAnnotations error
	ErrOnGetSpecs             error
	GotUserId                 *u.UserId
	GotTime                   *time.Time
	GotBox                    a.BoundingBox
	GotPolygon                a.Polygon
	GotUpdatableBox           a.BoundingBoxUpdatables
	GotUpdatablePoly          a.PolygonUpdatables
	ErrOnRemoveAnnotation     error
	UpdatedAnnotationId       a.AnnotationId
	UpdatedLabelId            lbl.LabelId
	RemovedAllAnnotations     bool
	ImageLabels               map[im.BaseImage][]a.ImageLabel
	BoundingBoxes             map[im.BaseImage][]a.BoundingBox
	Polygons                  map[im.BaseImage][]a.Polygon
	Specs                     im.Specs
	NoGroup                   bool
}

func (r *AnnotationRepo) Exists(id a.AnnotationId) (*bool, error) {
	exists := true
	for _, v := range r.ImageLabels {
		for _, v_ := range v {
			if v_.Id == id {
				return &exists, nil
			}
		}
	}
	for _, v := range r.BoundingBoxes {
		for _, v_ := range v {
			if v_.Id == id {
				return &exists, nil
			}
		}
	}
	for _, v := range r.Polygons {
		for _, v_ := range v {
			if v_.Id == id {
				return &exists, nil
			}
		}
	}

	exists = false
	return &exists, nil
}

func (r *AnnotationRepo) AddBoundingBox(
	imageId im.ImageId,
	collection clc.CollectionName,
	box a.BoundingBox,
) error {
	if r.ErrOnAddBoundingBox != nil {
		return r.ErrOnAddBoundingBox
	}
	r.BoundingBoxes[im.BaseImage{Id: imageId, Collection: collection}] = append(
		r.BoundingBoxes[im.BaseImage{Id: imageId, Collection: collection}],
		box,
	)
	return nil
}

func (r *AnnotationRepo) AddPolygon(
	imageId im.ImageId,
	collection clc.CollectionName,
	poly a.Polygon,
) error {
	if r.ErrOnAddPoly != nil {
		return r.ErrOnAddPoly
	}
	r.Polygons[im.BaseImage{Id: imageId, Collection: collection}] = append(
		r.Polygons[im.BaseImage{Id: imageId, Collection: collection}],
		poly,
	)

	return nil
}

func (r *AnnotationRepo) AddImageLabel(
	imageId im.ImageId,
	collection clc.CollectionName,
	imageLabel a.ImageLabel,
) error {
	if r.ErrOnAddLabel != nil {
		return r.ErrOnAddLabel
	}

	r.ImageLabels[im.BaseImage{Id: imageId, Collection: collection}] = append(
		r.ImageLabels[im.BaseImage{Id: imageId, Collection: collection}],
		imageLabel,
	)
	return nil
}

func (r *AnnotationRepo) UpdateBoundingBox(
	id a.AnnotationId,
	u a.BoundingBoxUpdatables,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	r.GotUpdatableBox = u
	r.GotUserId = userId
	r.GotTime = t
	return nil
}

func (r *AnnotationRepo) GroupOfAnnotation(id a.AnnotationId) (*string, error) {
	if r.NoGroup {
		return nil, nil
	}
	group := "my-group"
	return &group, nil
}

func (r *AnnotationRepo) UpdatePolygon(
	id a.AnnotationId,
	u a.PolygonUpdatables,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	r.GotUpdatablePoly = u
	r.GotUserId = userId
	r.GotTime = t
	return nil
}

func (r *AnnotationRepo) RemoveAnnotation(annotationId a.AnnotationId) error {
	if r.ErrOnRemoveAnnotation != nil {
		return r.ErrOnRemoveAnnotation
	}
	for k, v := range r.ImageLabels {
		for i, l := range v {
			if l.Id == annotationId {
				r.ImageLabels[k] = append(v[:i], v[i+1:]...)
				return nil
			}
		}
	}
	for k, v := range r.BoundingBoxes {
		for i, l := range v {
			if l.Id == annotationId {
				r.BoundingBoxes[k] = append(v[:i], v[i+1:]...)
				return nil
			}
		}
	}
	for k, v := range r.Polygons {
		for i, l := range v {
			if l.Id == annotationId {
				r.Polygons[k] = append(v[:i], v[i+1:]...)
				return nil
			}
		}
	}

	return nil
}

func (r *AnnotationRepo) UpdateLabelOfAnnotation(
	annotationId a.AnnotationId,
	labelId lbl.LabelId,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	r.UpdatedAnnotationId = annotationId
	r.UpdatedLabelId = labelId
	r.GotUserId = userId
	r.GotTime = t
	return nil
}

func (r *AnnotationRepo) FindBoundingBoxes(
	imageId im.ImageId,
	collection clc.CollectionName,
) ([]a.BoundingBox, error) {
	if r.ErrOnFindBoundingBoxes != nil {
		return nil, r.ErrOnFindBoundingBoxes
	}
	b, ok := r.BoundingBoxes[im.BaseImage{Id: imageId, Collection: collection}]
	if !ok {
		return nil, nil
	}

	return b, nil
}

func (r *AnnotationRepo) FindPolygons(
	imageId im.ImageId,
	collection clc.CollectionName,
) ([]a.Polygon, error) {
	if r.ErrOnFindPolygons != nil {
		return nil, r.ErrOnFindPolygons
	}
	p, ok := r.Polygons[im.BaseImage{Id: imageId, Collection: collection}]
	if !ok {
		return nil, nil
	}

	return p, nil
}

func (r *AnnotationRepo) FindImageLabels(
	imageId im.ImageId,
	collection clc.CollectionName,
) ([]a.ImageLabel, error) {
	if r.ErrOnFindImageLabels != nil {
		return nil, r.ErrOnFindImageLabels
	}
	l, ok := r.ImageLabels[im.BaseImage{Id: imageId, Collection: collection}]
	if !ok {
		return nil, nil
	}
	return l, nil
}

func (r *AnnotationRepo) RemoveAllAnnotations(imageId im.ImageId, collection string) error {
	if r.ErrOnRemoveAllAnnotations != nil {
		return r.ErrOnRemoveAllAnnotations
	}
	return nil
}

func NewAnnotationRepo() AnnotationRepo {
	return AnnotationRepo{
		ImageLabels:   make(map[im.BaseImage][]a.ImageLabel),
		BoundingBoxes: make(map[im.BaseImage][]a.BoundingBox),
		Polygons:      make(map[im.BaseImage][]a.Polygon),
	}
}
