// Package published holds the values someone else publishes and the engine
// reckons with: the euro's exchange rate and the models' prices. Every
// source works the same way: a fetch function reads the publisher, a file in
// the release holds what it read when the release was made, and a running
// site fetches again at its start and once a day, keeping the result in
// memory.
package published

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// ErrUnreachable says a fetch failed because the publisher did not answer.
var ErrUnreachable = errors.New("source unreachable")

// dayLayout is the form of a day, monthLayout of a month.
const (
	dayLayout   = "2006-01-02"
	monthLayout = "2006-01"
)

// Source is one publisher's values, in a form T of its own.
//
// It starts from the release's file and takes what Refresh fetches. A fetched
// value more than tenfold above or below the release's is dropped, and the
// release's stays. When the publisher does not answer, the values it had stay.
type Source[T any] struct {
	name string
	// file is the release's file, in release/.
	file string
	url  string

	// fetch reads the publisher: the values after have, joined to have. From
	// the zero T it reads everything the release's file holds.
	fetch func(ctx context.Context, url string, have T, today string) (T, error)
	// vet is fetched without the values far off the release's, which it names.
	vet func(release, fetched T) (T, []string)
	// differences names where a release's file is behind what was fetched.
	differences func(release, fetched T) []string

	mu       sync.RWMutex
	released T
	current  T
}

// releaseFile is a source's file as the release holds it.
func releaseFile(name string) []byte {
	raw, err := releaseFiles.ReadFile("release/" + name)
	if err != nil {
		panic(fmt.Sprintf("published: %s: %v", name, err))
	}
	return raw
}

// newSource is a source starting from a release's file.
func newSource[T any](s *Source[T], release []byte) *Source[T] {
	if err := json.Unmarshal(release, &s.released); err != nil {
		panic(fmt.Sprintf("published: %s: %v", s.file, err))
	}
	s.current = s.released
	return s
}

// Name says what the source publishes.
func (s *Source[T]) Name() string { return s.name }

// File is the name of the source's file in the release.
func (s *Source[T]) File() string { return s.file }

// Current is the values as they stand: the release's, with what the last
// fetch brought.
func (s *Source[T]) Current() T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.current
}

// Refresh fetches the publisher and takes the plausible values. An error
// leaves the values as they were.
func (s *Source[T]) Refresh(ctx context.Context) error {
	fetched, err := s.fetch(ctx, s.url, s.Current(), s.today())
	if err != nil {
		return fmt.Errorf("%s: %w", s.name, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	kept, dropped := s.vet(s.released, fetched)
	for _, d := range dropped {
		slog.Warn("published value dropped, more than tenfold off the release's", "source", s.name, "value", d)
	}
	s.current = kept
	return nil
}

// Fresh fetches everything the release's file holds and answers the file:
// indented JSON.
func (s *Source[T]) Fresh(ctx context.Context) ([]byte, error) {
	var none T
	fetched, err := s.fetch(ctx, s.url, none, s.today())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.name, err)
	}
	raw, err := json.MarshalIndent(fetched, "", "  ")
	return append(raw, '\n'), err
}

// Check fetches the publisher and names where the release's file is behind
// it. The error is ErrUnreachable when the publisher did not answer.
func (s *Source[T]) Check(ctx context.Context) ([]string, error) {
	var none T
	fetched, err := s.fetch(ctx, s.url, none, s.today())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.name, err)
	}
	return s.differences(s.released, fetched), nil
}

func (s *Source[T]) today() string { return time.Now().UTC().Format(dayLayout) }

// Published is a source, whatever its form.
type Published interface {
	Name() string
	File() string
	Refresh(ctx context.Context) error
	Fresh(ctx context.Context) ([]byte, error)
	Check(ctx context.Context) ([]string, error)
}

// Sources is every source.
func Sources() []Published { return []Published{ExchangeRates, ModelPrices} }

// Follow keeps the sources current while ctx lives: it fetches each now and
// then once a day. A source that fails keeps its values until the next day.
func Follow(ctx context.Context) {
	for {
		for _, s := range Sources() {
			if err := s.Refresh(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("published values not fetched, the last known stay", "error", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(24 * time.Hour):
		}
	}
}

// plausible reports whether a fetched value is within tenfold of the
// release's. A value the release lacks may appear; one it has may not vanish.
func plausible(released, fetched float64) bool {
	if released == 0 {
		return true
	}
	return fetched <= released*10 && fetched >= released/10
}

// get reads a URL; a publisher that does not answer with 200 is unreachable.
func get(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s answers %s", ErrUnreachable, url, resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	return body, nil
}
