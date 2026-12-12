package published

import "embed"

// releaseFiles are the sources' files as the release holds them, written by
// cmd/published with the sources' own fetch functions.
//
//go:embed release/*.json
var releaseFiles embed.FS
