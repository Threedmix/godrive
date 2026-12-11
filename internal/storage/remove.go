package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *Storage) Remove(name string) error {
	name = strings.TrimSuffix(name, "/")

	if err := validateName(name); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return fmt.Errorf("open storage root: %w", err)
	}
	defer root.Close()

	if err := root.Remove(filepath.FromSlash(name)); err != nil {
		return fmt.Errorf("remove %q: %w", name, err)
	}

	return nil
}
