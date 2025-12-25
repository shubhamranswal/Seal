package util

import (
	"errors"
	"os"
	"path/filepath"
)

var ErrFileExists = errors.New("output file already exists")

// ReadFileFully reads the entire file into memory.
func ReadFileFully(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// WriteFileAtomic writes data to a file atomically.
// It fails if the target file already exists.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	// Prevent accidental overwrite
	if _, err := os.Stat(path); err == nil {
		return ErrFileExists
	}

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".seal_tmp_*")
	if err != nil {
		return err
	}

	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}

	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmpName, path)
}
