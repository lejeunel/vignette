package list

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	m "github.com/lejeunel/vignette/entities/meta"
)

type MetaDataRepo interface {
	List(clc.CollectionName, im.ImageId) ([]m.MetaData, error)
}
