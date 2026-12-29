package fake

import (
	"bytes"
	"io"
)

type FileStore struct {
	ErrOnStore      error
	ErrOnGet        error
	ErrOnDelete     error
	ErrOnExists     error
	NumDeletedItems int
	NumGets         int
	GotData         []byte
	Files           map[string][]byte
}

func (r *FileStore) content(name string) []byte {
	if data, ok := r.Files[name]; ok {
		return data
	}
	return nil
}

func (r *FileStore) Store(name string, reader io.Reader) error {
	if r.ErrOnStore != nil {
		return r.ErrOnStore
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	if r.Files == nil {
		r.Files = map[string][]byte{}
	}
	r.Files[name] = data
	r.GotData = data
	return nil
}

func (r *FileStore) GetReaderAt(name string) (io.ReaderAt, int64, error) {
	data := r.content(name)
	return bytes.NewReader(data), int64(len(data)), nil
}

func (r *FileStore) Delete(name string) error {
	if r.ErrOnDelete != nil {
		return r.ErrOnDelete
	}
	delete(r.Files, name)
	r.NumDeletedItems += 1
	return nil
}

func (r *FileStore) Get(name string) (io.ReadCloser, error) {
	r.NumGets += 1
	if r.ErrOnGet != nil {
		return nil, r.ErrOnGet
	}
	return io.NopCloser(bytes.NewReader(r.content(name))), nil
}

func (r *FileStore) Exists(name string) (bool, error) {
	if r.ErrOnExists != nil {
		return false, r.ErrOnExists
	}
	if _, ok := r.Files[name]; ok {
		return true, nil
	}
	return false, nil
}
