package ingester

import (
	"archive/zip"
	"bytes"

	clc "github.com/lejeunel/vignette/entities/collection"
	is "github.com/lejeunel/vignette/modules/image-store"
	st "github.com/lejeunel/vignette/shared/testing"
)

type ArchiveTesting struct {
	is.TestStore
	ArchiveIngester
	clc.Collection
	*bytes.Reader
	Size int64
}

func MakeZipArchive(files map[string][]byte) (*bytes.Reader, int64) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			panic(err)
		}

		if _, err := w.Write(data); err != nil {
			panic(err)
		}
	}

	if err := zw.Close(); err != nil {
		panic(err)
	}

	data := buf.Bytes()
	return bytes.NewReader(data), int64(len(data))
}

func Setup() ArchiveTesting {
	it := is.SetupTestStore()
	ing := New(&it.ImageStore)
	archive, size := MakeZipArchive(
		map[string][]byte{
			"image1.jpg": st.TestJPGImage,
			"image2.png": st.TestPNGImage,
		},
	)

	collection := clc.NewCollection(clc.NewCollectionId(), "destination-collection")
	it.CollectionRepo.Create(collection)

	return ArchiveTesting{it, ing, collection, archive, size}
}
