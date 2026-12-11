package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func (s *Storage) Move(oldName, newName string) error {
	oldName = strings.TrimSuffix(oldName, "/")
	newName = strings.TrimSuffix(newName, "/")

	if err := validateName(oldName); err != nil {
		return err
	}

	if err := validateName(newName); err != nil {
		return err
	}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return fmt.Errorf("open storage root: %w", err)
	}
	defer root.Close()

	if err := root.Rename(
		filepath.FromSlash(oldName),
		filepath.FromSlash(newName),
	); err != nil {
		return fmt.Errorf("move %q to %q: %w", oldName, newName, err)
	}

	return nil
}
