package fake

import (
	"bytes"
	"iter"
	"slices"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	e "github.com/lejeunel/vignette/shared/errors"
	pa "github.com/lejeunel/vignette/shared/pagination"
	pag "github.com/lejeunel/vignette/shared/pagination"
)

type ImageRepo struct {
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
	GotFilters                   im.FilterStr
	GotPagination                pa.PaginationParams
	GotOrdering                  im.OrderStr
	Count_                       int64
	IterateIDs_                  []im.ImageId
	Images                       []im.BaseImage
	ImagesInfo                   []im.ImageInfo
	Adjacent                     im.AdjacentImages
	ImageMissing                 bool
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
	if r.ImageMissing {
		return false, nil
	}
	return true, nil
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
	r.GotFilters = f
	r.GotPagination = p
	r.GotOrdering = o

	if r.ErrOnSlice != nil {
		return nil, nil, r.ErrOnSlice
	}

	result := []im.BaseImage{}
	collectionName := "a-collection"
	for range p.PageSize {
		result = append(result,
			im.BaseImage{
				Collection: collectionName,
				Id:         im.NewImageId(),
			})
	}
	count := int64(p.PageSize)
	return result, &count, nil
}

func (r *ImageRepo) AddImage(imageId im.ImageId, hash []byte, specs im.Specs) error {
	if r.ErrOnAddImage != nil {
		return r.ErrOnAddImage
	}
	r.ImagesInfo = append(r.ImagesInfo, im.ImageInfo{Id: imageId, Specs: specs, Hash: hash})
	return nil
}

func (r *ImageRepo) Delete(id im.ImageId) error {
	if r.ErrOnDeleteImage != nil {
		return r.ErrOnDeleteImage
	}
	r.ImagesInfo = slices.DeleteFunc(r.ImagesInfo, func(info im.ImageInfo) bool {
		return info.Id == id
	})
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
	return &r.Count_, nil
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
	return &r.Adjacent, nil
}

func (r *ImageRepo) PaginateCollection(
	name clc.CollectionName,
	pag pag.PaginationParams,
) ([]im.BaseImage, *int64, error) {
	count := int64(len(r.Images))
	return r.Images, &count, nil
}

func (r ImageRepo) IterateIDs(pageSize int) iter.Seq2[im.ImageId, error] {
	return func(yield func(im.ImageId, error) bool) {
		if r.ErrOnIterateIDs != nil {
			yield(im.ImageId{}, r.ErrOnIterateIDs)
			return
		}
		for id := range slices.Values(r.IterateIDs_) {
			if !yield(id, nil) {
				return
			}
		}
	}
}
