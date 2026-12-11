package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *Storage) Mkdir(name string) error {
	name = strings.TrimSuffix(name, "/")

	if err := validateName(name); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return fmt.Errorf("open storage root: %w", err)
	}
	defer root.Close()

	if err := root.MkdirAll(filepath.FromSlash(name), 0750); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}

	return nil
}
