package image_store

import (
	"iter"

	a "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	p "github.com/lejeunel/vignette/entities/annotation/polygon"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type AnnotationRepo interface {
	FindImageLabels(im.ImageId, clc.CollectionName) ([]a.ImageLabel, error)
	FindBoundingBoxes(im.ImageId, clc.CollectionName) ([]b.BoundingBox, error)
	FindPolygons(im.ImageId, clc.CollectionName) ([]p.Polygon, error)
	RemoveAllAnnotations(im.ImageId, clc.CollectionName) error
	AddImageLabel(im.ImageId, clc.CollectionName, a.ImageLabel) error
	AddBoundingBox(im.ImageId, clc.CollectionName, b.BoundingBox) error
	AddPolygon(im.ImageId, clc.CollectionName, p.Polygon) error
}

type CollectionRepo interface {
	Find(string) (*clc.Collection, error)
	Exists(string) (bool, error)
}

type ImageRepo interface {
	GetInfo(im.ImageId) (*im.ImageInfo, error)
	ImageExistsInCollection(im.ImageId, clc.CollectionName) (bool, error)
	RemoveImageFromCollection(im.ImageId, clc.CollectionName) error
	IsUsed(im.ImageId) (*bool, error)
	AddToCollection(im.ImageId, clc.CollectionName) error
	Delete(im.ImageId) error
	PaginateCollection(clc.CollectionName, pag.PaginationParams) ([]im.BaseImage, *int64, error)
	Slice(im.FilterStr, im.OrderStr, pag.PaginationParams) ([]im.BaseImage, *int64, error)
	IterateIDs(int) iter.Seq2[im.ImageId, error]
	AddImage(im.ImageId, []byte, im.Specs) error
	FindImageIdByHash([]byte) (*im.ImageId, error)
}

type LabelRepo interface {
	FindLabel(string) (*lbl.Label, error)
}

type MetaRepo interface {
	Add(clc.CollectionName, im.ImageId, string, any) error
	List(clc.CollectionName, im.ImageId) ([]m.MetaData, error)
	DeleteAll(clc.CollectionName, im.ImageId) error
}
