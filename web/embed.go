// Package web holds the built page. `mise run build` puts it in dist.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var files embed.FS

// Page is the built page: index.html and the files it loads.
func Page() fs.FS {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err) // the name is right above
	}
	return dist
}
