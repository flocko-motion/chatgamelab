// Package web holds the playback-engine: the frontend that talks to the
// session endpoints.
//
// Its sources live in frontend/engine and are built into dist/ by
// frontend/package.json's build:go, which schemaf runs before Go compiles.
// dist/ is gitignored build output, so a bare `go build` on a fresh checkout
// fails with the embed's own error until it has run.
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var assets embed.FS

// FS is the playback-engine's document root, served from the engine's own subtree so the
// page can address the API with relative URLs — the same build under the
// platform's mount point and under a standalone server.
func FS() fs.FS {
	sub, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
