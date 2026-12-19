package list

import (
	m "github.com/lejeunel/vignette/entities/meta"
)

type Request struct {
	ImageId    string
	Collection string
}

type Response struct {
	ImageId    string
	Collection string
	MetaData   []m.MetaData
}
