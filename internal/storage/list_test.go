package storage

import (
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Save("photo.jpg", strings.NewReader("photo")); err != nil {
		t.Fatal(err)
	}

	if err := store.Save("documents/report.pdf", strings.NewReader("report")); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List("")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].Name != "documents" || !entries[0].IsDir {
		t.Errorf("expected documents directory, got %+v", entries[0])
	}

	if entries[1].Name != "photo.jpg" || entries[1].IsDir {
		t.Errorf("expected photo.jpg file, got %+v", entries[1])
	}

	nested, err := store.List("documents/")
	if err != nil {
		t.Fatal(err)
	}

	if len(nested) != 1 || nested[0].Name != "report.pdf" {
		t.Errorf("unexpected nested directory contents: %+v", nested)
	}
}
