package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// replaceFile writes a whole new version of path, or leaves the old one alone.
func replaceFile(path string, write func(io.Writer) error) (err error) {
	file, err := os.CreateTemp(filepath.Dir(path), "*.tmp")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(file.Name()))
		}
	}()

	err = write(file)
	if err == nil {
		err = file.Sync()
	}
	// Close on every path, and before the rename: Windows can't move an open file.
	if err = errors.Join(err, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path) // readers see the old file or the new one
}

func main() {
	err := replaceFile("settings.txt", func(w io.Writer) error {
		_, err := fmt.Fprintln(w, "theme=dark")
		return err
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
