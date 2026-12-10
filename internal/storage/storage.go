package storage

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

var ErrInvalidName = errors.New("invalid file name")
var ErrNotRegular = errors.New("not a regular file")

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

func validateName(name string) error {
	if name == "." || !fs.ValidPath(name) ||
		strings.ContainsRune(name, 0) {
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	}

	if strings.HasPrefix(path.Base(name), ".upload-") {
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	}

	return nil
}

func (s *Storage) Save(name string, src io.Reader) error {
	if err := validateName(name); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return fmt.Errorf("open storage root: %w", err)
	}
	defer root.Close()

	name = filepath.FromSlash(name)
	dir := filepath.Dir(name)

	if dir != "." {
		if err := root.MkdirAll(dir, 0750); err != nil {
			return fmt.Errorf("create directory: %w", err)
		}
	}

	tempName := filepath.Join(dir, ".upload-"+rand.Text())

	file, err := root.OpenFile(
		tempName,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0600,
	)
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}

	defer func() {
		file.Close()
		root.Remove(tempName)
	}()

	if _, err := io.Copy(file, src); err != nil {
		return fmt.Errorf("write file: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("close file: %w", err)
	}

	if err := root.Rename(tempName, name); err != nil {
		return fmt.Errorf("rename file: %w", err)
	}

	return nil
}

func (s *Storage) Open(name string) (*os.File, error) {
	if err := validateName(name); err != nil {
		return nil, err
	}

	file, err := os.OpenInRoot(s.root, name)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("get file info: %w", err)
	}

	if !info.Mode().IsRegular() {
		file.Close()
		return nil, fmt.Errorf("%w: %q", ErrNotRegular, name)
	}

	return file, nil
}
