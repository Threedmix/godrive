package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Entry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
}

func (s *Storage) List(name string) ([]Entry, error) {
	if name == "" || name == "." {
		name = "."
	} else {
		name = strings.TrimSuffix(name, "/")

		if name == "" {
			return nil, fmt.Errorf("%w: invalid directory path", ErrInvalidName)
		}

		if err := validateName(name); err != nil {
			return nil, err
		}

		name = filepath.FromSlash(name)
	}

	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, fmt.Errorf("open storage root: %w", err)
	}
	defer root.Close()

	dir, err := root.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open directory: %w", err)
	}
	defer dir.Close()

	info, err := dir.Stat()
	if err != nil {
		return nil, fmt.Errorf("get directory info: %w", err)
	}

	if !info.IsDir() {
		return nil, fmt.Errorf("%q is not a directory", name)
	}

	entries, err := dir.ReadDir(-1)
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}

	result := make([]Entry, 0, len(entries))

	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".upload-") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("get file info: %w", err)
		}

		result = append(result, Entry{
			Name:  entry.Name(),
			IsDir: info.IsDir(),
			Size:  info.Size(),
		})
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}
