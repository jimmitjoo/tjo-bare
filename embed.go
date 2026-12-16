package main

import (
	"embed"
	"io/fs"
)

// Views and migrations are compiled into the binary, so a deploy is the binary,
// its environment and public/. all: keeps migrations/.gitkeep, without which an
// empty directory is not embeddable and the build fails.
//
//go:embed views all:migrations
var files embed.FS

// sub returns the embedded directory dir. fs.Sub fails only on an invalid
// name, and these are constants.
func sub(dir string) fs.FS {
	fsys, err := fs.Sub(files, dir)
	if err != nil {
		panic(err)
	}
	return fsys
}
