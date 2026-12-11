package storage

import "testing"

func TestMkdir(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if err := store.Mkdir("documents/work/"); err != nil {
		t.Fatal(err)
	}

	// Повторное создание существующей директории.
	if err := store.Mkdir("documents/work"); err != nil {
		t.Fatal(err)
	}

	entries, err := store.List("documents")
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	if entries[0].Name != "work" || !entries[0].IsDir {
		t.Errorf("expected work directory, got %+v", entries[0])
	}
}
