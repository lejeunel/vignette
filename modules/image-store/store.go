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
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fs "github.com/lejeunel/vignette/modules/file-store"
	kv "github.com/lejeunel/vignette/modules/string-validator"
	vv "github.com/lejeunel/vignette/modules/value-validator"
	e "github.com/lejeunel/vignette/shared/errors"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

// New builds an ImageStore. Ingestion additionally needs WithSpecsDetector;
// the other ingestion dependencies have defaults.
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

	// Ingestion dependencies.
	// NewHasher returns a fresh hash for each ingested image, so concurrent
	// ingestions never share hash state.
	NewHasher      func() hash.Hash
	SpecsDetector  ImageSpecsDetector
	KeyValidator   kv.Validator
	ValueValidator vv.Validator
	Clock          clockwork.Clock
}

func (s ImageStore) Find(base im.BaseImage) (*im.Image, error) {
	collection, err := s.CollectionRepo.Find(base.Collection)
	if err != nil {
		return nil, fmt.Errorf("fetching collection by name (%v): %w", base.Collection, err)
	}

	ok, err := s.ImageRepo.ImageExistsInCollection(base.Id, collection.Name)
	if err != nil {
		return nil, fmt.Errorf("checking whether image %v exists in collection %v: %w",
			base.Id, base.Collection, err)
	}
	if !ok {
		return nil, fmt.Errorf("checking whether image %v exists in collection %v: %w",
			base.Id, base.Collection, e.ErrNotFound)
	}

	labels, err := s.AnnotationRepo.FindImageLabels(base.Id, collection.Name)
	if err != nil {
		return nil, fmt.Errorf("fetching labels: %w", err)
	}

	boxes, err := s.AnnotationRepo.FindBoundingBoxes(base.Id, collection.Name)
	if err != nil {
		return nil, fmt.Errorf("fetching bounding boxes: %w", err)
	}

	polygons, err := s.AnnotationRepo.FindPolygons(base.Id, collection.Name)
	if err != nil {
		return nil, fmt.Errorf("fetching polygons: %w", err)
	}

	specs, err := s.ImageRepo.GetSpecs(base.Id)
	if err != nil {
		return nil, fmt.Errorf("fetching image specs: %w", err)
	}

	meta, err := s.MetaRepo.List(base.Collection, base.Id)
	if err != nil {
		return nil, fmt.Errorf("fetching image meta-data: %w", err)
	}

	image := &im.Image{
		Id:         base.Id,
		Collection: *collection, Labels: labels,
		BoundingBoxes: boxes,
		Polygons:      polygons,
		Specs:         *specs,
		Meta:          meta,
	}
	image.Opener = s.opener(image.Filename())

	return image, nil
}

// opener defers fetching the raw-data of an image to the moment it is read.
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
		image, err := s.Find(base)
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
	image, err := s.Find(im.BaseImage{Id: id, Collection: src})
	if err != nil {
		return fmt.Errorf("%w: finding source image: %w", errCtx, err)
	}

	// The copies are new annotations; they keep their original author and time.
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
		if err := s.writeAnnotations(tx, *image, dst); err != nil {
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
		image, err := s.Find(b)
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

// writeAnnotations writes the labels, bounding boxes, polygons and metadata of
// image into collection dst. Each annotation is written with its own Id,
// Author and Time, so callers set those beforehand.
func (s ImageStore) writeAnnotations(tx Repos, image im.Image, dst clc.CollectionName) error {
	for _, label := range image.Labels {
		if err := tx.AnnotationRepo.AddImageLabel(
			image.Id, dst, label, label.Author, label.Time,
		); err != nil {
			return fmt.Errorf("adding image label: %w", err)
		}
	}
	for _, box := range image.BoundingBoxes {
		if err := tx.AnnotationRepo.AddBoundingBox(
			image.Id, dst, box, box.Author, box.Time,
		); err != nil {
			return fmt.Errorf("adding bounding box: %w", err)
		}
	}
	for _, poly := range image.Polygons {
		if err := tx.AnnotationRepo.AddPolygon(
			image.Id, dst, poly, poly.Author, poly.Time,
		); err != nil {
			return fmt.Errorf("adding polygon: %w", err)
		}
	}
	for _, meta := range image.Meta {
		if err := tx.MetaRepo.Add(dst, image.Id, meta.Key, meta.Value); err != nil {
			return fmt.Errorf("adding metadata with key %v: %w", meta.Key, err)
		}
	}
	return nil
}
