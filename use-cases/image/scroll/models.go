package scroll

import (
	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
)

type Request struct {
	CurrentImageId    string
	CurrentCollection clc.CollectionName
	im.FilterStr
	im.OrderStr
}

type Response struct {
	Adj im.AdjacentImages
	im.FilterStr
	im.OrderStr
}
