package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Storage struct {
	root string
}

func New(root string) (*Storage, error) {
	if root == "" {
		return nil, fmt.Errorf("storage root is empty")
	}

	if err := os.MkdirAll(root, 0750); err != nil {
		return nil, fmt.Errorf("create storage directory: %w", err)
	}

	return &Storage{
		root: root,
	}, nil
}

func (s *Storage) Save(name string, src io.Reader) error {
	if name == "" || name == "." || name == ".." ||
		filepath.Base(name) != name {
		return fmt.Errorf("invalid file name: %q", name)
	}

	path := filepath.Join(s.root, name)

	file, err := os.CreateTemp(s.root, ".upload-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}

	defer func() {
		file.Close()
		os.Remove(file.Name())
	}()

	if _, err := io.Copy(file, src); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	if err := os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("rename file: %w", err)
	}

	return nil
}
