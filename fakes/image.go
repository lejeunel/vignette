package fake

import (
	"bytes"
	"fmt"
	"iter"
	"slices"
	"time"

	"go.tomakado.io/dumbql/match"
	dq "go.tomakado.io/dumbql/query"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type ImageFilterParser interface {
	Validate(q string) error
	Parse(q string) (dq.Expr, error)
}

type ImageOrderParser interface {
	Parse(q string) (im.OrderingArgs, error)
}

type ImageRepo struct {
	FilterParser                 ImageFilterParser
	OrderParser                  ImageOrderParser
	ErrOnRemoveImage             error
	ErrOnImageExistsInCollection error
	ErrOnImageExists             error
	ErrOnGetInfo                 error
	ErrOnAddToCollection         error
	ErrOnSlice                   error
	ErrOnAddImage                error
	ErrOnDeleteImage             error
	ErrOnFindHash                error
	ErrOnCount                   error
	ErrOnIterate                 error
	ErrOnIterateIDs              error
	ErrOnIsUsed                  error
	ErrOnGetAdjacent             error
	Images                       []im.BaseImage
	ImagesInfo                   map[im.ImageId]im.ImageInfo
}

func (r *ImageRepo) RemoveImageFromCollection(
	imageId im.ImageId,
	collection clc.CollectionName,
) error {
	if r.ErrOnRemoveImage != nil {
		return r.ErrOnRemoveImage
	}
	r.Images = slices.DeleteFunc(r.Images, func(img im.BaseImage) bool {
		return img.Id == imageId && img.Collection == collection
	})
	return nil
}

func (r *ImageRepo) ImageExists(imageId im.ImageId) (bool, error) {
	if r.ErrOnImageExists != nil {
		return false, r.ErrOnImageExists
	}
	for _, im := range r.Images {
		if im.Id == imageId {
			return true, nil
		}
	}
	return false, nil
}

func (r *ImageRepo) ImageExistsInCollection(
	imageId im.ImageId,
	collection clc.CollectionName,
) (bool, error) {
	if r.ErrOnImageExistsInCollection != nil {
		return false, r.ErrOnImageExistsInCollection
	}
	for _, image := range r.Images {
		if (image.Id == imageId) && (image.Collection == collection) {
			return true, nil
		}
	}
	return false, nil
}

func (r *ImageRepo) AddToCollection(imageId im.ImageId, collection clc.CollectionName) error {
	if r.ErrOnAddToCollection != nil {
		return r.ErrOnAddToCollection
	}
	r.Images = append(r.Images, im.BaseImage{Id: imageId, Collection: collection})
	return nil
}

func (r *ImageRepo) Slice(
	f im.FilterStr,
	o im.OrderStr, p pa.PaginationParams,
) ([]im.BaseImage, *int64, error) {
	if r.ErrOnSlice != nil {
		return nil, nil, r.ErrOnSlice
	}
	if err := pa.Validate(p.Page, p.PageSize); err != nil {
		return nil, nil, fmt.Errorf("slicing images: %w", err)
	}
	rows, err := r.query(f, o)
	if err != nil {
		return nil, nil, fmt.Errorf("slicing images: %w", err)
	}

	// the count is the total number of matches, not the size of the page
	count := int64(len(rows))
	start := min(int(p.Page-1)*p.PageSize, len(rows))
	end := min(start+p.PageSize, len(rows))
	result := make([]im.BaseImage, 0, end-start)
	for _, row := range rows[start:end] {
		result = append(result, row.BaseImage)
	}
	return result, &count, nil
}

func (r *ImageRepo) AddImage(imageId im.ImageId, hash []byte, specs im.Specs) error {
	if r.ErrOnAddImage != nil {
		return r.ErrOnAddImage
	}
	r.ImagesInfo[imageId] = im.ImageInfo{Id: imageId, Specs: specs, Hash: hash}
	return nil
}

func (r *ImageRepo) Delete(id im.ImageId) error {
	if r.ErrOnDeleteImage != nil {
		return r.ErrOnDeleteImage
	}
	delete(r.ImagesInfo, id)
	return nil
}

func (r *ImageRepo) FindImageIdByHash(hash []byte) (*im.ImageId, error) {
	if r.ErrOnFindHash != nil {
		return nil, r.ErrOnFindHash
	}
	for _, im := range r.ImagesInfo {
		if bytes.Equal(im.Hash, hash) {
			return &im.Id, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r *ImageRepo) Count(f im.FilterStr) (*int64, error) {
	if r.ErrOnCount != nil {
		return nil, r.ErrOnCount
	}
	rows, err := r.query(f, "")
	if err != nil {
		return nil, fmt.Errorf("counting using filters %v: %w", f, err)
	}
	count := int64(len(rows))
	return &count, nil
}

func (r ImageRepo) GetInfo(id im.ImageId) (*im.ImageInfo, error) {
	if r.ErrOnGetInfo != nil {
		return nil, r.ErrOnGetInfo
	}
	for _, im := range r.ImagesInfo {
		if im.Id == id {
			return &im, nil
		}
	}
	return nil, e.ErrNotFound
}

func (r ImageRepo) Iterate(f im.FilterStr, pageSize int) iter.Seq2[im.BaseImage, error] {
	return func(yield func(im.BaseImage, error) bool) {
		for img := range slices.Values(r.Images) {
			if !yield(img, nil) {
				return
			}
		}
	}
}

func (r *ImageRepo) IsUsed(id im.ImageId) (*bool, error) {
	if r.ErrOnIsUsed != nil {
		return nil, r.ErrOnIsUsed
	}
	isUsed := slices.ContainsFunc(r.Images, func(img im.BaseImage) bool {
		return img.Id == id
	})
	return &isUsed, nil
}

func (r *ImageRepo) GetAdjacent(
	id im.ImageId,
	c string,
	f im.FilterStr,
	o im.OrderStr,
	d im.ScrollingDirection,
) (*im.AdjacentImages, error) {
	if r.ErrOnGetAdjacent != nil {
		return nil, r.ErrOnGetAdjacent
	}
	rows, err := r.query(f, o)
	if err != nil {
		return nil, fmt.Errorf("getting adjacent images: %w", err)
	}

	idx := slices.IndexFunc(rows, func(row imageRow) bool {
		return row.Id == id && row.Collection == c
	})
	if idx < 0 {
		return nil, nil // mirrors sqlite
	}
	adj := im.AdjacentImages{}
	if idx > 0 {
		adj.Prev = &rows[idx-1].BaseImage
	}
	if idx < len(rows)-1 {
		adj.Next = &rows[idx+1].BaseImage
	}
	return &adj, nil
}

type imageRow struct {
	im.BaseImage
	IngestedAt time.Time
}

// filterTarget holds the fields a filter can be evaluated against. Keep it free
// of `dumbql:"-"` fields: the reflect router stops at the first skipped field
// and reports the queried field as missing, which the matcher treats as a match.
type filterTarget struct {
	Collection string `dumbql:"collection"`
}

// query filters and orders the image/collection pairs in memory. Rows with equal
// sort keys, or no ordering at all, keep insertion order.
func (r *ImageRepo) query(f im.FilterStr, o im.OrderStr) ([]imageRow, error) {
	rows := make([]imageRow, 0, len(r.Images))
	for _, img := range r.Images {
		rows = append(rows, imageRow{
			BaseImage:  img,
			IngestedAt: r.ImagesInfo[img.Id].IngestedAt,
		})
	}

	if f != "" {
		// Validate against the schema first: the matcher treats unknown fields
		// as matching everything.
		if err := r.FilterParser.Validate(f); err != nil {
			return nil, fmt.Errorf("validating filter %v: %v: %w", f, err, e.ErrValidation)
		}
		expr, err := r.FilterParser.Parse(f)
		if err != nil {
			return nil, fmt.Errorf("parsing filter %v: %v: %w", f, err, e.ErrValidation)
		}
		m := &match.StructMatcher{}
		rows = slices.DeleteFunc(rows, func(row imageRow) bool {
			return !expr.Match(&filterTarget{Collection: row.Collection}, m)
		})
	}

	args, err := r.OrderParser.Parse(o)
	if err != nil {
		return nil, fmt.Errorf("parsing ordering %v: %w", o, err)
	}
	slices.SortStableFunc(rows, func(a, b imageRow) int {
		for _, arg := range args {
			// the default parser only accepts ingested_at
			c := a.IngestedAt.Compare(b.IngestedAt)
			if arg.Order == im.DescOrder {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
	return rows, nil
}

// PaginateCollection is Slice restricted to one collection, ordered by
// ingestion time.
func (r *ImageRepo) PaginateCollection(
	name clc.CollectionName,
	p pag.PaginationParams,
) ([]im.BaseImage, *int64, error) {
	return r.Slice(fmt.Sprintf("collection:%q", name), "ingested_at", p)
}

// IterateIDs yields the id of every image in a collection, once each even when
// the image is in several collections, in the order images were first added.
// pageSize is only validated: there is no paging in memory.
func (r ImageRepo) IterateIDs(pageSize int) iter.Seq2[im.ImageId, error] {
	return func(yield func(im.ImageId, error) bool) {
		if r.ErrOnIterateIDs != nil {
			yield(im.ImageId{}, r.ErrOnIterateIDs)
			return
		}
		if pageSize < 1 {
			yield(
				im.ImageId{},
				fmt.Errorf("iterating image ids: page size %v: %w", pageSize, e.ErrValidation),
			)
			return
		}
		seen := make(map[im.ImageId]bool)
		for _, img := range r.Images {
			if seen[img.Id] {
				continue
			}
			seen[img.Id] = true
			if !yield(img.Id, nil) {
				return
			}
		}
	}
}

func NewImageRepo() ImageRepo {
	return NewImageRepoWithParsers(MakeImageQueryParsers())
}

func NewImageRepoWithParsers(fp ImageFilterParser, op ImageOrderParser) ImageRepo {
	return ImageRepo{
		FilterParser: fp,
		OrderParser:  op,
		ImagesInfo:   make(map[im.ImageId]im.ImageInfo),
	}
}
