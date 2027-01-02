package image_store

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	e "github.com/lejeunel/vignette/shared/errors"

	a "github.com/lejeunel/vignette/entities/annotation"
	an "github.com/lejeunel/vignette/entities/annotation"
	b "github.com/lejeunel/vignette/entities/annotation/box"
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	lbl "github.com/lejeunel/vignette/entities/label"
	m "github.com/lejeunel/vignette/entities/meta"
	u "github.com/lejeunel/vignette/entities/user"
)

type ImageSpecsDetector interface {
	Detect(io.Reader) (*im.Specs, io.Reader, error)
}

func (s ImageStore) Ingest(r IngestRequest) (*IngestResponse, error) {
	errCtx := "ingesting image"
	if s.SpecsDetector == nil {
		return nil, fmt.Errorf("%v: no image specs detector configured: %w", errCtx, e.ErrInternal)
	}
	collection, err := s.findCollectionByName(r.Collection)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", errCtx, err)
	}

	imageId := im.NewImageId()
	image, err := s.buildImage(imageId, *collection, r.Labels, r.BoundingBoxes,
		r.Polygons, r.Meta)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", errCtx, err)
	}

	specs, reader, err := s.SpecsDetector.Detect(r.Reader)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", errCtx, err)
	}

	image.Specs = *specs
	hash, err := s.storeRawData(*image, reader)
	if err != nil {
		return nil, fmt.Errorf("%v: %w", errCtx, err)
	}
	specs.IngestedAt = s.Clock.Now()
	if err := s.Transactor.RunInTx(func(tx Repos) error {
		if err := s.ingestImage(tx, r.UserId, image, *hash, *specs); err != nil {
			fname, errFname := image.Filename()
			if errFname != nil {
				return errors.Join(err, errFname)
			}
			s.FileStore.Delete(*fname)
			return err
		}
		return nil
	}); err != nil {
		return nil, fmt.Errorf("%v: %w", errCtx, err)
	}

	return &IngestResponse{ImageId: image.Id, Collection: collection.Name}, nil
}

func (s ImageStore) storeRawData(image im.Image, reader io.Reader) (*[]byte, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	hasher := s.NewHasher()
	if _, err := hasher.Write(data); err != nil {
		return nil, err
	}
	hash := hasher.Sum(nil)

	if err := s.ensureDuplicateImageDoesNotExists(hash); err != nil {
		return nil, err
	}

	fname, err := image.Filename()
	if err != nil {
		return nil, err
	}
	if err := s.FileStore.Store(*fname, bytes.NewReader(data)); err != nil {
		return nil, err
	}

	return &hash, nil
}

func (s ImageStore) ingestImage(
	tx Repos,
	authorId u.UserId,
	image *im.Image,
	hash []byte,
	specs im.Specs,
) error {
	now := s.Clock.Now()

	if err := tx.ImageRepo.AddImage(image.Id, hash, specs); err != nil {
		return fmt.Errorf("adding image: %w", err)
	}

	for i := range image.Labels {
		image.Labels[i].Author, image.Labels[i].Time = &authorId, &now
	}
	for i := range image.BoundingBoxes {
		image.BoundingBoxes[i].Author, image.BoundingBoxes[i].Time = &authorId, &now
	}
	for i := range image.Polygons {
		image.Polygons[i].Author, image.Polygons[i].Time = &authorId, &now
	}

	if err := s.Transactor.RunInTx(func(tx Repos) error {
		if err := tx.ImageRepo.AddToCollection(image.Id, image.Collection.Name); err != nil {
			return fmt.Errorf("adding image to collection: %w", err)
		}
		if err := s.saveAnnotationsAndMeta(tx, image.Id, image.Collection.Name,
			image.Labels, image.BoundingBoxes,
			image.Polygons, image.Meta); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}

func (s ImageStore) buildImage(id im.ImageId, collection clc.Collection, labelNames []string,
	bboxes []b.BoundingBoxRequest, polygons []a.PolygonRequest, meta []m.MetaData,
) (*im.Image, error) {
	image := im.NewImage(collection, im.WithId(id))

	if err := s.appendLabels(&image, labelNames); err != nil {
		return nil, err
	}

	if err := s.appendBoundingBoxes(&image, bboxes); err != nil {
		return nil, err
	}
	if err := s.appendPolygons(&image, polygons); err != nil {
		return nil, err
	}
	if err := s.appendMeta(&image, meta); err != nil {
		return nil, err
	}

	return &image, nil
}

func (s ImageStore) appendLabels(image *im.Image, labelNames []string) error {
	for _, labelName := range labelNames {
		label, err := s.findLabelByName(labelName)
		if err != nil {
			return err
		}
		if err := image.AddLabel(an.NewImageLabel(*label)); err != nil {
			return err
		}
	}
	return nil
}

func (s ImageStore) appendBoundingBoxes(image *im.Image, bboxes []b.BoundingBoxRequest) error {
	baseErr := fmt.Errorf("appending bounding boxes")
	for _, bbox := range bboxes {
		label, err := s.findLabelByName(bbox.Label)
		if err != nil {
			return fmt.Errorf("%w: %w", baseErr, err)
		}
		box_ := b.NewBoundingBox(
			bbox.Xc,
			bbox.Yc,
			bbox.Width,
			bbox.Height,
			*label,
		)
		if err := image.AddBoundingBox(box_); err != nil {
			return fmt.Errorf("%w: %w", baseErr, err)
		}
	}
	return nil
}

func (s ImageStore) appendPolygons(image *im.Image, polygons []a.PolygonRequest) error {
	baseErr := fmt.Errorf("appending polygons")
	for _, p := range polygons {
		label, err := s.findLabelByName(p.Label)
		if err != nil {
			return fmt.Errorf("%w: %w", baseErr, err)
		}
		polygon_ := a.NewPolygon(
			a.NewAnnotationId(),
			p.Points,
			*label,
		)
		if err := image.AddPolygon(polygon_); err != nil {
			return fmt.Errorf("%w: %w", baseErr, err)
		}
	}
	return nil
}

func (s ImageStore) appendMeta(image *im.Image, meta []m.MetaData) error {
	baseErr := fmt.Errorf("appending metadata")
	for _, md := range meta {
		if err := s.KeyValidator.Validate(md.Key); err != nil {
			return fmt.Errorf("%w: validating key %v: %w", baseErr, md.Key, err)
		}
		if err := s.ValueValidator.Validate(md.Value); err != nil {
			return fmt.Errorf("%w: validating value of key %v: %w", baseErr, md.Key, err)
		}
	}
	image.Meta = meta
	return nil
}

func (s ImageStore) findCollectionByName(name string) (*clc.Collection, error) {
	collection, err := s.CollectionRepo.Find(name)
	baseErr := fmt.Errorf("finding collection with name %v", name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", baseErr, err)
	}
	return collection, nil
}

func (s ImageStore) findLabelByName(name string) (*lbl.Label, error) {
	baseErr := fmt.Errorf("fetching label by name %v", name)
	label, err := s.LabelRepo.FindLabel(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", baseErr, err)
	}
	return label, nil
}

func (s ImageStore) ensureDuplicateImageDoesNotExists(hash []byte) error {
	baseErr := fmt.Errorf(
		"ensuring that duplicate image does not exist using hex hash %v",
		hex.EncodeToString(hash),
	)
	duplicateId, err := s.ImageRepo.FindImageIdByHash(hash)
	if duplicateId != nil {
		return fmt.Errorf(
			"%w: found duplicate image with id %v: %w",
			baseErr,
			*duplicateId,
			e.ErrDuplicate,
		)
	}

	if errors.Is(err, e.ErrNotFound) {
		return nil
	}
	return err
}
