package main

import (
	"os"
	"path/filepath"
)

// plant writes a tree of empty files, with this config for ls-lint at its root.
func plant(root, config string, paths []string) error {
	last := ""
	for _, path := range paths {
		if folder := filepath.Dir(path); folder != last {
			if err := os.MkdirAll(filepath.Join(root, folder), 0o755); err != nil {
				return err
			}
			last = folder
		}
		if err := os.WriteFile(filepath.Join(root, path), nil, 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(root, ".ls-lint.yml"), []byte(config), 0o644)
}
