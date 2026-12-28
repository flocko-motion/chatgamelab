package avatar

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"testing"
)

func pngOf(t *testing.T, width, height int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// What follows the image in the file is not kept.
func TestParsePictureKeepsOnlyThePixels(t *testing.T) {
	clean := pngOf(t, 8, 8)
	picture, err := ParsePicture(append(bytes.Clone(clean), "<script>"...))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(picture.Bytes(), clean) {
		t.Error("the stored picture is not the pixels alone")
	}
}

func TestParsePictureRefuses(t *testing.T) {
	whole := pngOf(t, 8, 8)
	for name, file := range map[string][]byte{
		"nothing":        nil,
		"another format": []byte("GIF89a"),
		"truncated":      whole[:len(whole)-20],
		"too wide":       pngOf(t, maxPictureSide+1, 1),
		"too large":      append(bytes.Clone(whole), make([]byte, maxPictureBytes)...),
	} {
		if _, err := ParsePicture(file); !errors.Is(err, ErrNoPicture) {
			t.Errorf("%s: %v, want ErrNoPicture", name, err)
		}
	}
}
