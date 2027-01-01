package raw

import (
	"fmt"
	"io"

	im "github.com/lejeunel/vignette/entities/image"
)

type Interface interface {
	Execute(Request, OutputPort)
}

type FileGetter interface {
	Get(string) (io.ReadCloser, error)
}

type Repo interface {
	GetInfo(im.ImageId) (*im.ImageInfo, error)
}

type Interactor struct {
	FileGetter
	Repo
}

func New(fileGetter FileGetter, repo Repo) Interactor {
	return Interactor{FileGetter: fileGetter, Repo: repo}
}

func (i Interactor) Execute(id string, out OutputPort) {
	errCtx := "reading raw image data"
	imageId, err := im.NewImageIdFromString(id)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
		return
	}
	info, err := i.Repo.GetInfo(imageId)
	if err != nil {
		out.Error(fmt.Errorf("%v: fetching image specifications: %w", errCtx, err))
		return
	}
	fname, err := im.MakeImageFileName(imageId, info.MIMEType)
	if err != nil {
		out.Error(fmt.Errorf("%v: %w", errCtx, err))
	}
	reader, err := i.FileGetter.Get(*fname)
	if err != nil {
		out.Error(fmt.Errorf("%v: fetching raw-data: %w", errCtx, err))
		return
	}

	out.SuccessReadRawImage(Response{ReadCloser: reader, Specs: info.Specs})
}
