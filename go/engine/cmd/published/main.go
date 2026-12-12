// Command published brings the release's files of published values up to
// date: the euro's exchange rate and the models' prices, each fetched with
// the function a running site fetches it with.
//
//	published           # fetch, and write the files
//	published -check    # fetch, and fail where a file is behind its source
//
// Run it in go/engine. The check passes with a warning when a source does not
// answer, and a month the exchange rates lack is no failure: a site fetches
// it itself.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"engine/published"
)

func main() {
	check := flag.Bool("check", false, "fail where a file is behind its source, and write nothing")
	dir := flag.String("dir", "published/release", "the directory of the release's files")
	flag.Parse()

	ctx := context.Background()
	failed := false
	for _, source := range published.Sources() {
		if *check {
			failed = !checked(ctx, source) || failed
			continue
		}
		file, err := source.Fresh(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			failed = true
			continue
		}
		path := filepath.Join(*dir, source.File())
		if err := os.WriteFile(path, file, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			failed = true
			continue
		}
		fmt.Printf("%s: wrote %s\n", source.Name(), path)
	}
	if failed {
		os.Exit(1)
	}
}

// checked reports whether a source's file holds what the source publishes,
// saying what it found. A source that does not answer passes with a warning,
// in the form GitHub shows on the pull request.
func checked(ctx context.Context, source published.Published) bool {
	differences, err := source.Check(ctx)
	switch {
	case errors.Is(err, published.ErrUnreachable):
		fmt.Printf("::warning title=Published values unchecked::%v\n", err)
		return true
	case err != nil:
		fmt.Fprintln(os.Stderr, err)
		return false
	case len(differences) == 0:
		fmt.Printf("%s: %s is up to date\n", source.Name(), source.File())
		return true
	}
	fmt.Fprintf(os.Stderr, "%s: %s is behind its source; run `go run ./cmd/published` in go/engine and add the result to the pull request\n", source.Name(), source.File())
	for _, d := range differences {
		fmt.Fprintln(os.Stderr, "  "+d)
	}
	return false
}
