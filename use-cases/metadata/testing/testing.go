package testing

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	fk "github.com/lejeunel/vignette/fakes"
	is "github.com/lejeunel/vignette/modules/image-store"
)

type Testing struct {
	im.Image
	clc.Collection
	*fk.CollectionRepo
	*fk.ImageRepo
	*fk.MetaDataRepo
	*fk.StringValidator
	*fk.ValueValidator
	*is.ImageStore
}

func Setup() Testing {
	collection := clc.NewCollection(clc.NewCollectionId(), "my-collection")
	image := im.NewImage(im.NewImageId(), collection, im.WithType(im.JPEG))
	metaRepo := fk.NewMetaDataRepo()
	ts := is.SetupTestStore()
	ts.CollectionRepo.Create(collection)
	ts.ImageRepo.AddImage(image.Id, image.Hash, image.Specs)
	ts.ImageRepo.AddToCollection(image.Id, collection.Name)
	sv := fk.StringValidator{}
	vv := fk.ValueValidator{}
	return Testing{
		image,
		collection,
		ts.CollectionRepo,
		ts.ImageRepo,
		&metaRepo,
		&sv,
		&vv,
		&ts.ImageStore,
	}
}
