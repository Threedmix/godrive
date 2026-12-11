package storage

import (
	"errors"
	"os"
	"strings"
	"testing"
)

func TestMove(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		"documents/old.txt",
		strings.NewReader("Hello GoDrive"),
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Mkdir("archive"); err != nil {
		t.Fatal(err)
	}

	if err := store.Move(
		"documents/old.txt",
		"archive/new.txt",
	); err != nil {
		t.Fatal(err)
	}

	file, err := store.Open("archive/new.txt")
	if err != nil {
		t.Fatal(err)
	}
	file.Close()

	_, err = store.Open("documents/old.txt")
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected file not to exist, got %v", err)
	}
}

func TestMoveDirectory(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save(
		"photos/2025/photo.jpg",
		strings.NewReader("photo"),
	); err != nil {
		t.Fatal(err)
	}

	if err := store.Move("photos/2025", "photos/archive"); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List("photos/archive")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 || entries[0].Name != "photo.jpg" {
		t.Fatalf("unexpected directory contents: %+v", entries)
	}
}

func TestMoveMissingFile(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	err = store.Move("missing.txt", "new.txt")
	if err == nil {
		t.Fatal("expected error when moving missing file")
	}
}
