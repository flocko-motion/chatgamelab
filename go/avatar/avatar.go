// package: avatar / the heads live characters speak through
// type:    logic
// job:     checks an uploaded head and writes it anew from the numbers it read
// limits:  no storage and no rights (-> core); it cannot tell what a head looks like
package avatar

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// A head is an offset.ply: one Gaussian per vertex of the rig, 17 numbers
// each, all heads alike in size and header (experiments/make-avatar).
const (
	gaussians = 20018
	fields    = 17
)

var header = func() []byte {
	names := strings.Fields("x y z nx ny nz f_dc_0 f_dc_1 f_dc_2 opacity scale_0 scale_1 scale_2 rot_0 rot_1 rot_2 rot_3")
	var b strings.Builder
	fmt.Fprintf(&b, "ply\nformat binary_little_endian 1.0\nelement vertex %d\n", gaussians)
	for _, name := range names {
		fmt.Fprintf(&b, "property float %s\n", name)
	}
	b.WriteString("end_header\n")
	return []byte(b.String())
}()

// Size is the size of every head, in bytes.
var Size = len(header) + gaussians*fields*4

// limits are each field's range, by its place in a row.
var limits = [fields][2]float32{
	{-0.15, 0.15}, {-0.15, 0.15}, {-0.15, 0.15}, // metres from the rig's vertex
	{0, 0}, {0, 0}, {0, 0}, // normals, unused
	{0, 1}, {0, 1}, {0, 1}, // RGB
	{-7, 7},                               // opacity, a logit
	{-26, -4.6}, {-26, -4.6}, {-26, -4.6}, // size, a logarithm: at most a centimetre
	{-1.01, 1.01}, {-1.01, 1.01}, {-1.01, 1.01}, {-1.01, 1.01}, // a unit quaternion
}

// ErrNoHead is why a file is refused; the errors around it say what is wrong.
var ErrNoHead = errors.New("this is no head")

// Head is a checked head. Only Parse makes one.
type Head struct{ data []byte }

// Parse checks an uploaded head: its size, its header, and that every number
// is finite and in its range. It keeps the numbers only, not the file.
func Parse(file []byte) (*Head, error) {
	if len(file) != Size {
		return nil, fmt.Errorf("%w: it has %d bytes, not %d", ErrNoHead, len(file), Size)
	}
	if !bytes.Equal(file[:len(header)], header) {
		return nil, fmt.Errorf("%w: its header is another", ErrNoHead)
	}
	data := make([]byte, 0, Size)
	data = append(data, header...)
	rest := file[len(header):]
	for i := range gaussians * fields {
		n := math.Float32frombits(binary.LittleEndian.Uint32(rest[i*4:]))
		limit := limits[i%fields]
		// Written so that NaN, which compares as false, is refused too.
		if !(n >= limit[0] && n <= limit[1]) {
			return nil, fmt.Errorf("%w: number %d of Gaussian %d is out of range", ErrNoHead, i%fields+1, i/fields+1)
		}
		data = binary.LittleEndian.AppendUint32(data, math.Float32bits(n))
	}
	return &Head{data: data}, nil
}

// Bytes is the head as an offset.ply.
func (h *Head) Bytes() []byte { return h.data }
