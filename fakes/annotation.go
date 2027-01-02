package fake

import (
	"slices"
	"time"

	a "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	u "github.com/lejeunel/vignette/entities/user"
)

type AnnotationRepo struct {
	ErrOnAddPoly              error
	ErrOnAddLabel             error
	ErrOnAddBoundingBox       error
	ErrOnUpdate               error
	ErrOnFindPolygons         error
	ErrOnFindBoundingBoxes    error
	ErrOnFindImageLabels      error
	ErrOnRemoveAllAnnotations error
	ErrOnRemoveAnnotation     error
	ErrOnIsUsed               error
	ImageLabels               map[im.BaseImage][]a.ImageLabel
	BoundingBoxes             map[im.BaseImage][]b.BoundingBox
	Polygons                  map[im.BaseImage][]p.Polygon
	Collections               *CollectionRepo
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
	box b.BoundingBox,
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
	poly p.Polygon,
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
	u b.BoundingBoxUpdatables,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	if b := r.findBoundingBox(id); b != nil {
		b.Label, b.Author, b.Time = u.Label, userId, t
		b.Xc, b.Yc, b.Width, b.Height, b.Angle = u.Xc, u.Yc, u.Width, u.Height, u.Angle
	}
	return nil
}

func (r *AnnotationRepo) GroupOfAnnotation(id a.AnnotationId) (*string, error) {
	if r.Collections == nil {
		return nil, nil
	}
	image, ok := r.imageOfAnnotation(id)
	if !ok {
		return nil, nil
	}
	for _, c := range r.Collections.Collections {
		if c.Name == image.Collection {
			return c.Group, nil
		}
	}
	return nil, nil
}

func (r *AnnotationRepo) imageOfAnnotation(id a.AnnotationId) (im.BaseImage, bool) {
	for k, v := range r.ImageLabels {
		if slices.ContainsFunc(v, func(l a.ImageLabel) bool { return l.Id == id }) {
			return k, true
		}
	}
	for k, v := range r.BoundingBoxes {
		if slices.ContainsFunc(v, func(b b.BoundingBox) bool { return b.Id == id }) {
			return k, true
		}
	}
	for k, v := range r.Polygons {
		if slices.ContainsFunc(v, func(p p.Polygon) bool { return p.Id == id }) {
			return k, true
		}
	}
	return im.BaseImage{}, false
}

func (r *AnnotationRepo) UpdatePolygon(
	id a.AnnotationId,
	u p.PolygonUpdatables,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	if p := r.findPolygon(id); p != nil {
		p.Label, p.Author, p.Time, p.Points = u.Label, userId, t, u.Points
	}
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
	label lbl.Label,
	userId *u.UserId,
	t *time.Time,
) error {
	if r.ErrOnUpdate != nil {
		return r.ErrOnUpdate
	}
	if l := r.findImageLabel(annotationId); l != nil {
		l.Label, l.Author, l.Time = label, userId, t
	}
	if b := r.findBoundingBox(annotationId); b != nil {
		b.Label, b.Author, b.Time = label, userId, t
	}
	if p := r.findPolygon(annotationId); p != nil {
		p.Label, p.Author, p.Time = label, userId, t
	}
	return nil
}

func (r *AnnotationRepo) LabelIsUsed(name string) (*bool, error) {
	if r.ErrOnIsUsed != nil {
		return nil, r.ErrOnIsUsed
	}
	exists := true
	for _, v := range r.ImageLabels {
		for _, l := range v {
			if l.Label.Name == name {
				return &exists, nil
			}
		}
	}
	for _, v := range r.BoundingBoxes {
		for _, l := range v {
			if l.Label.Name == name {
				return &exists, nil
			}
		}
	}
	for _, v := range r.Polygons {
		for _, l := range v {
			if l.Label.Name == name {
				return &exists, nil
			}
		}
	}
	exists = false
	return &exists, nil
}

func (r *AnnotationRepo) findImageLabel(id a.AnnotationId) *a.ImageLabel {
	for _, labels := range r.ImageLabels {
		for i := range labels {
			if labels[i].Id == id {
				return &labels[i]
			}
		}
	}
	return nil
}

func (r *AnnotationRepo) findBoundingBox(id a.AnnotationId) *b.BoundingBox {
	for _, boxes := range r.BoundingBoxes {
		for i := range boxes {
			if boxes[i].Id == id {
				return &boxes[i]
			}
		}
	}
	return nil
}

func (r *AnnotationRepo) findPolygon(id a.AnnotationId) *p.Polygon {
	for _, polys := range r.Polygons {
		for i := range polys {
			if polys[i].Id == id {
				return &polys[i]
			}
		}
	}
	return nil
}

func (r *AnnotationRepo) FindBoundingBoxes(
	imageId im.ImageId,
	collection clc.CollectionName,
) ([]b.BoundingBox, error) {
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
) ([]p.Polygon, error) {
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
		BoundingBoxes: make(map[im.BaseImage][]b.BoundingBox),
		Polygons:      make(map[im.BaseImage][]p.Polygon),
	}
}

func NewAnnotationWithGroupsRepo(collections *CollectionRepo) AnnotationRepo {
	r := NewAnnotationRepo()
	r.Collections = collections
	return r
}
