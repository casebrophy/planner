// Package recordingfile keeps recordings as files in one directory.
package recordingfile

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Store struct {
	dir string
}

// NewStore constructs a Store, creating the directory if needed.
func NewStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("recordings directory: %w", err)
	}
	return &Store{dir: dir}, nil
}

// Save writes the audio under a temporary name first, so that an upload that breaks
// off never leaves half a file in place.
func (s *Store) Save(id uuid.UUID, r io.Reader) (int64, error) {
	tmp, err := os.CreateTemp(s.dir, "upload-*.tmp")
	if err != nil {
		return 0, fmt.Errorf("create temp: %w", err)
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	n, err := io.Copy(tmp, r)
	if err != nil {
		return 0, fmt.Errorf("write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return 0, fmt.Errorf("sync: %w", err)
	}
	if err := os.Rename(tmp.Name(), s.Original(id)); err != nil {
		return 0, fmt.Errorf("rename: %w", err)
	}
	return n, nil
}

func (s *Store) Remove(id uuid.UUID) error {
	if err := os.Remove(s.Original(id)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Original has no extension: the uploaded format is whatever the device recorded.
func (s *Store) Original(id uuid.UUID) string {
	return filepath.Join(s.dir, id.String())
}

func (s *Store) Playback(id uuid.UUID) string {
	return filepath.Join(s.dir, id.String()+".mp3")
}
