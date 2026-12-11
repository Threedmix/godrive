package storage

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestRemove(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	// Создаём и удаляем файл.
	if err := store.Save("documents/report.txt", strings.NewReader("report")); err != nil {
		t.Fatal(err)
	}

	if err := store.Remove("documents/report.txt"); err != nil {
		t.Fatal(err)
	}

	_, err = store.Open("documents/report.txt")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file not to exist, got %v", err)
	}

	// Создаём и удаляем пустую директорию.
	if err := store.Mkdir("documents/empty"); err != nil {
		t.Fatal(err)
	}

	if err := store.Remove("documents/empty/"); err != nil {
		t.Fatal(err)
	}

	// Проверяем, что непустую директорию удалить нельзя.
	if err := store.Save("documents/keep.txt", strings.NewReader("keep")); err != nil {
		t.Fatal(err)
	}

	if err := store.Remove("documents"); err == nil {
		t.Fatal("expected error when removing non-empty directory")
	}
}
