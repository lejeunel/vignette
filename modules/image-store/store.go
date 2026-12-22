package image_store

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"iter"
	"strings"

	"github.com/jonboulle/clockwork"
	a "github.com/lejeunel/vignette/entities/annotation"
	an "github.com/lejeunel/vignette/entities/annotation"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
	fs "github.com/lejeunel/vignette/modules/file-store"
	kv "github.com/lejeunel/vignette/modules/string-validator"
	vv "github.com/lejeunel/vignette/modules/value-validator"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

func New(
	r Repos,
	t Transactor,
	f fs.FileStore,
	fv FilterValidator,
	ov OrderingValidator,
	opts ...Option,
) ImageStore {
	s := ImageStore{
		Repos:             r,
		Transactor:        t,
		FileStore:         f,
		FilterValidator:   fv,
		OrderingValidator: ov,
		NewHasher:         sha256.New,
		KeyValidator:      kv.NewNameValidator(),
		ValueValidator:    vv.BaseTypeValidator{},
		Clock:             clockwork.NewRealClock(),
	}
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

type Option func(*ImageStore)

// WithSpecsDetector sets the detector that reads the format and size of
// ingested images. Ingest fails without one.
func WithSpecsDetector(d ImageSpecsDetector) Option {
	return func(s *ImageStore) {
		s.SpecsDetector = d
	}
}

// WithHasher sets the hash used to detect duplicate images (default sha256).
func WithHasher(newHasher func() hash.Hash) Option {
	return func(s *ImageStore) {
		s.NewHasher = newHasher
	}
}

func WithClock(c clockwork.Clock) Option {
	return func(s *ImageStore) {
		s.Clock = c
	}
}

func WithKeyValidator(v kv.Validator) Option {
	return func(s *ImageStore) {
		s.KeyValidator = v
	}
}

func WithValueValidator(v vv.Validator) Option {
	return func(s *ImageStore) {
		s.ValueValidator = v
	}
}

type Transactor interface {
	RunInTx(fn func(Repos) error) error
}

type FilterValidator interface {
	Validate(im.FilterStr) error
}

type OrderingValidator interface {
	Validate(im.OrderStr) error
}

type Repos struct {
	ImageRepo
	CollectionRepo
	AnnotationRepo
	MetaRepo
	LabelRepo
}

type ImageStore struct {
	Repos
	Transactor
	fs.FileStore
	FilterValidator
	OrderingValidator
	NewHasher      func() hash.Hash
	SpecsDetector  ImageSpecsDetector
	KeyValidator   kv.Validator
	ValueValidator vv.Validator
	Clock          clockwork.Clock
}

func (s ImageStore) Find(id im.ImageId, collectionName clc.CollectionName) (*im.Image, error) {
	collection, err := s.CollectionRepo.Find(collectionName)
	if err != nil {
		return nil, fmt.Errorf("fetching collection by name (%v): %w", collectionName, err)
	}

	ok, err := s.ImageRepo.ImageExistsInCollection(id, collectionName)
	if err != nil {
		return nil, fmt.Errorf("checking whether image %v exists in collection %v: %w",
			id, collectionName, err)
	}
	if !ok {
		return nil, fmt.Errorf("checking whether image %v exists in collection %v: %w",
			id, collectionName, e.ErrNotFound)
	}

	labels, err := s.AnnotationRepo.FindImageLabels(id, collectionName)
	if err != nil {
		return nil, fmt.Errorf("fetching labels: %w", err)
	}

	boxes, err := s.AnnotationRepo.FindBoundingBoxes(id, collectionName)
	if err != nil {
		return nil, fmt.Errorf("fetching bounding boxes: %w", err)
	}

	polygons, err := s.AnnotationRepo.FindPolygons(id, collectionName)
	if err != nil {
		return nil, fmt.Errorf("fetching polygons: %w", err)
	}

	specs, err := s.ImageRepo.GetSpecs(id)
	if err != nil {
		return nil, fmt.Errorf("fetching image specs: %w", err)
	}

	meta, err := s.MetaRepo.List(collectionName, id)
	if err != nil {
		return nil, fmt.Errorf("fetching image meta-data: %w", err)
	}

	image := &im.Image{
		Id:            id,
		Collection:    *collection,
		Labels:        labels,
		BoundingBoxes: boxes,
		Polygons:      polygons,
		Specs:         *specs,
		Meta:          meta,
	}
	image.Opener = s.opener(image.Filename())

	return image, nil
}

func (s ImageStore) opener(filename string) im.Opener {
	return func() (io.ReadCloser, error) {
		reader, err := s.FileStore.Get(filename)
		if err != nil {
			return nil, fmt.Errorf("fetching raw data: %w", err)
		}
		return reader, nil
	}
}

func (s ImageStore) PaginateCollection(
	name clc.CollectionName,
	p pag.PaginationParams,
) ([]im.Image, *pag.Pagination, error) {
	errCtx := fmt.Errorf("paginating collection %v", name)

	clcExists, err := s.CollectionRepo.Exists(name)
	if err != nil {
		return nil, nil, fmt.Errorf(
			"%w: checking existence of collection with name %v: %w",
			errCtx,
			name,
			err,
		)
	}
	if !clcExists {
		return nil, nil, fmt.Errorf(
			"%w: checking existence of collection with name %v: %w",
			errCtx,
			name,
			e.ErrNotFound,
		)
	}

	base, count, err := s.ImageRepo.PaginateCollection(name, p)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", errCtx, err)
	}
	images := []im.Image{}
	for _, base := range base {
		image, err := s.Find(base.Id, base.Collection)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: %w", errCtx, err)
		}
		images = append(images, *image)
	}
	pagination := pag.New(p.Page, p.PageSize, *count)
	return images, &pagination, nil
}

func (s ImageStore) DeleteAsset(id im.ImageId) error {
	specs, err := s.ImageRepo.GetSpecs(id)
	if err != nil {
		return fmt.Errorf("fetching image specs")
	}
	return s.FileStore.Delete(fmt.Sprintf("%v.%v", id, strings.Split(specs.MIMEType, "/")[1]))
}

func (s ImageStore) Delete(id im.ImageId, collection clc.CollectionName) error {
	errCtx := fmt.Errorf("deleting image")
	if err := s.Transactor.RunInTx(func(tx Repos) error {
		if err := tx.AnnotationRepo.RemoveAllAnnotations(id, collection); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
		if err := tx.MetaRepo.DeleteAll(collection, id); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
		if err := tx.ImageRepo.RemoveImageFromCollection(id, collection); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
		return nil
	}); err != nil {
		return err
	}

	isUsed, err := s.ImageRepo.IsUsed(id)
	if err != nil {
		return fmt.Errorf(
			"%w: checking whether image %v is used in another collection: %w",
			errCtx,
			id,
			err,
		)
	}
	if !*isUsed {
		if err := s.DeleteAsset(id); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
		if err := s.ImageRepo.Delete(id); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
	}
	return nil
}

func (s ImageStore) DeleteBatch(ids []im.ImageId, collection clc.CollectionName) error {
	for _, id := range ids {
		if err := s.Delete(id, collection); err != nil {
			return err
		}
	}
	return nil
}

func (s ImageStore) ShallowCopy(
	id im.ImageId,
	dst clc.CollectionName,
) error {
	errCtx := fmt.Errorf("shallow-copying image %v to collection %v", id, dst)
	if err := s.ImageRepo.AddToCollection(id, dst); err != nil {
		return fmt.Errorf("%w: adding image to collection: %w", errCtx, err)
	}
	return nil
}

func (s ImageStore) DeepCopy(
	src clc.CollectionName,
	id im.ImageId,
	dst clc.CollectionName,
) error {
	errCtx := fmt.Errorf("deep-copying image %v from collection %v to collection %v", id, src, dst)
	image, err := s.Find(id, src)
	if err != nil {
		return fmt.Errorf("%w: finding source image: %w", errCtx, err)
	}

	for i := range image.Labels {
		image.Labels[i].Id = a.NewAnnotationId()
	}
	for i := range image.BoundingBoxes {
		image.BoundingBoxes[i].Id = a.NewAnnotationId()
	}
	for i := range image.Polygons {
		image.Polygons[i].Id = a.NewAnnotationId()
	}

	if err := s.Transactor.RunInTx(func(tx Repos) error {
		if err := tx.ImageRepo.AddToCollection(image.Id, dst); err != nil {
			return fmt.Errorf("%w: adding image to collection: %w", errCtx, err)
		}
		if err := s.saveAnnotationsAndMeta(tx, image.Id, dst,
			image.Labels, image.BoundingBoxes,
			image.Polygons, image.Meta); err != nil {
			return fmt.Errorf("%w: %w", errCtx, err)
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (s ImageStore) Slice(
	f im.FilterStr,
	o im.OrderStr,
	p pag.PaginationParams,
) ([]im.Image, *pag.Pagination, error) {
	errCtx := "slicing images"
	baseImages, count, err := s.ImageRepo.Slice(f, o, p)
	if err != nil {
		return nil, nil, fmt.Errorf("%v: %w", errCtx, err)
	}

	images := []im.Image{}
	for _, b := range baseImages {
		image, err := s.Find(b.Id, b.Collection)
		if err != nil {
			return nil, nil, fmt.Errorf("%v: building aggregate: %w", errCtx, err)
		}
		images = append(images, *image)
	}
	pagination := pag.New(p.Page, p.PageSize, *count)
	return images, &pagination, nil
}

func (s ImageStore) Exists(id im.ImageId) (*bool, error) {
	specs, err := s.ImageRepo.GetSpecs(id)
	if err != nil {
		return nil, fmt.Errorf("fetching image specs: %w", err)
	}
	result, err := s.FileStore.Exists(im.MakeImageFileName(id, specs.MIMEType))
	if err != nil {
		return nil, fmt.Errorf("checking image file: %w", err)
	}
	return &result, nil
}

func (s ImageStore) IterateImageIDs(pageSize int) iter.Seq2[im.ImageId, error] {
	return s.ImageRepo.IterateIDs(pageSize)
}

func (s ImageStore) saveMeta(tx Repos,
	id im.ImageId, dst clc.CollectionName,
	metas []m.MetaData,
) error {
	for _, meta := range metas {
		if err := tx.MetaRepo.Add(dst, id, meta.Key, meta.Value); err != nil {
			return fmt.Errorf("adding metadata with key %v: %w", meta.Key, err)
		}
	}
	return nil
}

func (s ImageStore) saveAnnotationsAndMeta(tx Repos,
	id im.ImageId, dst clc.CollectionName,
	labels []an.ImageLabel,
	boxes []an.BoundingBox,
	polys []an.Polygon,
	metas []m.MetaData,
) error {
	for _, label := range labels {
		if err := tx.AnnotationRepo.AddImageLabel(
			id, dst, label, label.Author, label.Time,
		); err != nil {
			return fmt.Errorf("adding image label: %w", err)
		}
	}
	for _, box := range boxes {
		if err := tx.AnnotationRepo.AddBoundingBox(
			id, dst, box, box.Author, box.Time,
		); err != nil {
			return fmt.Errorf("adding bounding box: %w", err)
		}
	}
	for _, poly := range polys {
		if err := tx.AnnotationRepo.AddPolygon(
			id, dst, poly, poly.Author, poly.Time,
		); err != nil {
			return fmt.Errorf("adding polygon: %w", err)
		}
	}

	if err := s.saveMeta(tx, id, dst, metas); err != nil {
		return err
	}
	return nil
}
