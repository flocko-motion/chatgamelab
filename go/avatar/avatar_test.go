package avatar

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"strings"
	"testing"
)

// shipped is the offset.ply of a head the app ships: a real one, made by others.
func shipped(t *testing.T) []byte {
	t.Helper()
	z, err := zip.OpenReader("../../frontend/engine/avatar/Jane.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, f := range z.File {
		if strings.HasSuffix(f.Name, "offset.ply") {
			r, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
	}
	t.Fatal("no offset.ply")
	return nil
}

func TestARealHeadPassesUnchanged(t *testing.T) {
	file := shipped(t)
	head, err := Parse(file)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(head.Bytes(), file) {
		t.Error("the head came out changed")
	}
}

func TestWhatIsNoHeadIsRefused(t *testing.T) {
	with := func(field int, n float32) func([]byte) []byte {
		return func(f []byte) []byte {
			binary.LittleEndian.PutUint32(f[len(header)+(1000*fields+field)*4:], math.Float32bits(n))
			return f
		}
	}
	for name, change := range map[string]func([]byte) []byte{
		"empty":             func([]byte) []byte { return nil },
		"truncated":         func(f []byte) []byte { return f[:len(f)-1] },
		"too long":          func(f []byte) []byte { return append(f, 0) },
		"another header":    func(f []byte) []byte { f[0] = 'P'; return f },
		"not a number":      with(0, float32(math.NaN())),
		"infinite":          with(10, float32(math.Inf(-1))),
		"far from the rig":  with(1, 0.2),
		"a normal":          with(3, 0.1),
		"too bright":        with(6, 1.5),
		"too opaque":        with(9, 50),
		"a huge Gaussian":   with(11, 0),
		"a wild quaternion": with(13, 3),
	} {
		if _, err := Parse(change(shipped(t))); !errors.Is(err, ErrNoHead) {
			t.Errorf("%s: %v, want ErrNoHead", name, err)
		}
	}
}
