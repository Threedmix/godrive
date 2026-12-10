package storage

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
)

func TestSave(t *testing.T) {
	root := t.TempDir()

	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}

	content := "Hello, GoDrive!"

	err = store.Save("hello.txt", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(root, "hello.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestSaveInvalidName(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	err = store.Save("../hello.txt", strings.NewReader("test"))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestSaveFailedUpload(t *testing.T) {
	root := t.TempDir()

	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}

	err = store.Save("hello.txt", strings.NewReader("original"))
	if err != nil {
		t.Fatal(err)
	}

	err = store.Save("hello.txt", iotest.ErrReader(os.ErrInvalid))
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	data, err := os.ReadFile(filepath.Join(root, "hello.txt"))
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != "original" {
		t.Errorf("original file was modified: %q", data)
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Error("temporary files were not removed")
	}
}

func TestOpen(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	content := "Hello, GoDrive!"

	err = store.Save("hello.txt", strings.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}

	file, err := store.Open("hello.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestSaveNestedFile(t *testing.T) {
	root := t.TempDir()

	store, err := New(root)
	if err != nil {
		t.Fatal(err)
	}

	name := "documents/work/report.txt"
	content := "Hello, GoDrive!"

	if err := store.Save(name, strings.NewReader(content)); err != nil {
		t.Fatal(err)
	}

	file, err := store.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}

	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}
