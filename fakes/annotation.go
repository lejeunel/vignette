package fake

import (
	"slices"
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
	GotImageId                im.ImageId
	GotCollection             clc.CollectionName
	GotUserId                 *u.UserId
	GotTime                   *time.Time
	GotBox                    a.BoundingBox
	GotPolygon                a.Polygon
	AddedAnnotationId         *a.AnnotationId
	AddedLabelId              lbl.LabelId
	AddedOnImageId            im.ImageId
	AddedOnCollection         clc.CollectionName
	GotUpdatableBox           a.BoundingBoxUpdatables
	GotUpdatablePoly          a.PolygonUpdatables
	GotRemovedAnnotation      a.AnnotationId
	ErrOnRemoveAnnotation     error
	UpdatedAnnotationId       a.AnnotationId
	UpdatedLabelId            lbl.LabelId
	NumBoundingBoxesAdded     int
	NumImageLabelsAdded       int
	NumPolygonsAdded          int
	RemovedAllAnnotations     bool
	Labels                    []a.ImageLabel
	ImageLabels               map[im.BaseImage][]a.ImageLabel
	BoundingBoxes             []a.BoundingBox
	Polygons                  []a.Polygon
	Specs                     im.Specs
	NoGroup                   bool
	ExistingAnnotations       []a.AnnotationId
}

func (r *AnnotationRepo) Exists(id a.AnnotationId) (*bool, error) {
	exists := true
	if !slices.Contains(r.ExistingAnnotations, id) {
		exists = false
	}
	return &exists, nil
}

func (r *AnnotationRepo) AddBoundingBox(
	imageId im.ImageId,
	collection clc.CollectionName,
	box a.BoundingBox,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnAddBoundingBox != nil {
		return r.ErrOnAddBoundingBox
	}
	r.GotImageId = imageId
	r.GotCollection = collection
	r.GotBox = box
	r.AddedAnnotationId = &box.Id
	r.GotUserId = userId
	r.GotTime = t
	r.NumBoundingBoxesAdded += 1
	return nil
}

func (r *AnnotationRepo) AddPolygon(
	imageId im.ImageId,
	collection clc.CollectionName,
	poly a.Polygon,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnAddPoly != nil {
		return r.ErrOnAddPoly
	}
	r.GotImageId = imageId
	r.GotCollection = collection
	r.GotPolygon = poly
	r.AddedAnnotationId = &poly.Id
	r.GotUserId = userId
	r.GotTime = t
	r.NumPolygonsAdded += 1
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
	r.GotRemovedAnnotation = annotationId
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
	if r.BoundingBoxes != nil {
		return r.BoundingBoxes, nil
	}
	return nil, nil
}

func (r *AnnotationRepo) FindPolygons(
	imageId im.ImageId,
	collection clc.CollectionName,
) ([]a.Polygon, error) {
	if r.ErrOnFindPolygons != nil {
		return nil, r.ErrOnFindPolygons
	}
	if r.Polygons != nil {
		return r.Polygons, nil
	}
	return nil, nil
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
	r.RemovedAllAnnotations = true
	return nil
}

func NewAnnotationRepo() AnnotationRepo {
	return AnnotationRepo{ImageLabels: make(map[im.BaseImage][]a.ImageLabel)}
}
