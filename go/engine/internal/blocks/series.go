package blocks

import (
	"crypto/rand"
	"strconv"
)

// Series gives the texts of one source their names. Blocks fed by the same
// source hold the same Series: each counts the texts it receives, whatever
// comes of them, so the n-th has the same name at every one of them, and what
// they make of it can be put together again. A Series is new with every run, so
// a resumed session never gives a name twice. The zero Series names nothing.
type Series struct{ run string }

// NewSeries begins a series with names no other has.
func NewSeries() Series { return Series{run: rand.Text()[:12]} }

// name is the n-th text's, "" from the zero Series.
func (s Series) name(n int) string {
	if s.run == "" {
		return ""
	}
	return s.run + "-" + strconv.Itoa(n)
}
