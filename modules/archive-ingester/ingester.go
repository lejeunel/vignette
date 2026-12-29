package ingester

import (
	"archive/zip"
	"fmt"

	clc "github.com/lejeunel/vignette/entities/collection"
	im "github.com/lejeunel/vignette/entities/image"
	ii "github.com/lejeunel/vignette/modules/image-store"
)

type ImageStore interface {
	DeleteBatch([]im.ImageId, clc.CollectionName) error
	Ingest(r ii.IngestRequest) (*ii.IngestResponse, error)
}

type ArchiveIngester struct {
	ImageStore
}

func New(is ImageStore) ArchiveIngester {
	return ArchiveIngester{is}
}

func (i ArchiveIngester) Ingest(r Request) (Response, error) {
	errCtx := fmt.Errorf("ingesting zip archive")

	resp := Response{Collection: r.Collection}

	zr, err := zip.NewReader(r.ReaderAt, r.Size)
	if err != nil {
		return resp, fmt.Errorf("%w: %w", errCtx, err)
	}

	var lastErr error
	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}

		reader, err := file.Open()
		if err != nil {
			lastErr = fmt.Errorf("%w: opening file %v: %w", errCtx, file, err)
			break
		}

		r, err := i.ImageStore.Ingest(
			ii.IngestRequest{UserId: r.UserId, Collection: r.Collection, Reader: reader},
		)
		if err == nil {
			resp.ImageIds = append(resp.ImageIds, r.ImageId)
		}

		if err != nil {
			reader.Close()
			lastErr = fmt.Errorf("%w: ingesting file %v: %w", errCtx, file.Name, err)
			break
		}

		if err := reader.Close(); err != nil {
			lastErr = fmt.Errorf("%w: closing image reader for file %v: %w", errCtx, file, err)
			break
		}
	}

	if lastErr != nil {
		if err := i.ImageStore.DeleteBatch(resp.ImageIds, resp.Collection); err != nil {
			return resp, fmt.Errorf("%w: %w: %w", errCtx, lastErr, err)
		}
		return resp, lastErr
	}

	return resp, nil
}
