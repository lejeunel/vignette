package ingester

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIngestArchive(t *testing.T) {
	s := Setup()
	r, err := s.ArchiveIngester.Ingest(Request{
		ReaderAt: s.Reader, Size: s.Size,
		Collection: s.Collection.Name,
	})
	assert.NoError(t, err)
	assert.Equal(t, 2, len(r.ImageIds))
}
