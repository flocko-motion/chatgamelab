package avatar

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
)

// A head's picture, as the browser takes it from the preview.
const (
	maxPictureBytes = 2 << 20
	maxPictureSide  = 1024 // pixels
)

// ErrNoPicture is why a picture is refused; the errors around it say what is wrong.
var ErrNoPicture = errors.New("this is no picture of a head")

// Picture is a checked picture of a head. Only ParsePicture makes one.
type Picture struct{ data []byte }

// ParsePicture checks an uploaded picture, a PNG of limited size, and writes
// it anew: only its pixels are kept, not the file.
func ParsePicture(file []byte) (*Picture, error) {
	if len(file) > maxPictureBytes {
		return nil, fmt.Errorf("%w: it has more than %d bytes", ErrNoPicture, maxPictureBytes)
	}
	size, err := png.DecodeConfig(bytes.NewReader(file)) // before the pixels: a small file can hold a huge image
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoPicture, err)
	}
	if size.Width > maxPictureSide || size.Height > maxPictureSide {
		return nil, fmt.Errorf("%w: it has more than %d pixels a side", ErrNoPicture, maxPictureSide)
	}
	var pixels image.Image
	if pixels, err = png.Decode(bytes.NewReader(file)); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoPicture, err)
	}
	var b bytes.Buffer
	if err := png.Encode(&b, pixels); err != nil {
		return nil, err
	}
	return &Picture{data: b.Bytes()}, nil
}

// Bytes is the picture as a PNG.
func (p *Picture) Bytes() []byte { return p.data }
