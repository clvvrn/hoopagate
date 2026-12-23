package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var dist embed.FS

var Static = mustSub()

func mustSub() fs.FS {
	static, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}

	return static
}
