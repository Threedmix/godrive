package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
)

const maxWorkers = 4

func runTransfers(files []string, transfer func(string) error) error {
	seen := make(map[string]bool)

	for _, file := range files {
		name := filepath.Base(file)

		if seen[name] {
			return fmt.Errorf("duplicate destination name: %s", name)
		}

		seen[name] = true
	}

	jobs := make(chan int)
	results := make([]error, len(files))

	var wg sync.WaitGroup

	for i := 0; i < min(maxWorkers, len(files)); i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index := range jobs {
				err := transfer(files[index])
				if err != nil {
					results[index] = fmt.Errorf("%s: %w", files[index], err)
				}
			}
		}()
	}

	for i := range files {
		jobs <- i
	}

	close(jobs)
	wg.Wait()

	return errors.Join(results...)
}
