// Command site writes the website of Conventional Files into a folder, site/dist unless one is named. The pages also open from there without a server.
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	folder := "site/dist"
	if len(os.Args) > 1 {
		folder = os.Args[1]
	}
	if err := build(".", folder); err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}

// build reads the project at root and writes the site into folder.
func build(root, folder string) error {
	folder = filepath.Clean(folder)
	from, err := read(root, folder)
	if err != nil {
		return err
	}
	pages, err := from.pages()
	if err != nil {
		return err
	}
	return save(folder, pages)
}
