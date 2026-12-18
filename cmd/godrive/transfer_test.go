package main

import (
	"errors"
	"testing"
	"time"
)

func TestRunTransfers(t *testing.T) {
	files := []string{"a", "b", "c", "d", "e"}

	started := make(chan struct{}, len(files))
	release := make(chan struct{})
	done := make(chan error, 1)

	go func() {
		done <- runTransfers(files, func(file string) error {
			started <- struct{}{}
			<-release
			return nil
		})
	}()

	for i := 0; i < maxWorkers; i++ {
		select {
		case <-started:
		case <-time.After(3 * time.Second):
			close(release)
			t.Fatal("workers did not start concurrently")
		}
	}

	close(release)

	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestTransferError(t *testing.T) {
	expected := errors.New("transfer failed")

	err := runTransfers([]string{"a", "b"}, func(file string) error {
		if file == "b" {
			return expected
		}
		return nil
	})

	if !errors.Is(err, expected) {
		t.Fatalf("expected %v, got %v", expected, err)
	}
}
