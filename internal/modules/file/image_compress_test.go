package file

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/deepteams/webp"
)

func TestCompressImageToWebP_ResizesAndEncodesValidWebP(t *testing.T) {
	// Generate a 2000x1500 PNG with gradient pixels
	src := image.NewNRGBA(image.Rect(0, 0, 2000, 1500))
	for y := 0; y < 1500; y++ {
		for x := 0; x < 2000; x++ {
			src.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x * 255) / 2000),
				G: uint8((y * 255) / 1500),
				B: uint8(((x + y) * 255) / 3500),
				A: 255,
			})
		}
	}

	var rawPNG bytes.Buffer
	if err := png.Encode(&rawPNG, src); err != nil {
		t.Fatalf("failed to encode test PNG: %v", err)
	}

	out, w, h, err := compressImageToWebP(bytes.NewReader(rawPNG.Bytes()), DefaultImageMaxDim, DefaultWebPQuality)
	if err != nil {
		t.Fatalf("compressImageToWebP failed: %v", err)
	}
	if w != 1600 || h != 1200 {
		t.Fatalf("expected resized 1600x1200, got %dx%d", w, h)
	}
	if len(out) < 12 || string(out[:4]) != "RIFF" || string(out[8:12]) != "WEBP" {
		t.Fatalf("output does not have valid RIFF/WEBP header")
	}

	decoded, err := webp.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("failed to decode output WebP: %v", err)
	}
	if decoded.Bounds().Dx() != 1600 || decoded.Bounds().Dy() != 1200 {
		t.Fatalf("decoded dimensions mismatch: %dx%d", decoded.Bounds().Dx(), decoded.Bounds().Dy())
	}
	if len(out) >= rawPNG.Len() {
		t.Fatalf("expected WebP (%d bytes) to be smaller than PNG (%d bytes)", len(out), rawPNG.Len())
	}
	t.Logf("PNG: %d bytes -> WebP: %d bytes (%.1f%% smaller)", rawPNG.Len(), len(out), (1-float64(len(out))/float64(rawPNG.Len()))*100)
}

func TestReplaceExtWithWebP(t *testing.T) {
	if got := replaceExtWithWebP("../evil/avatar.JPG"); got != "avatar.webp" {
		t.Fatalf("expected avatar.webp, got %q", got)
	}
	if got := replaceExtWithWebP("photo.png"); got != "photo.webp" {
		t.Fatalf("expected photo.webp, got %q", got)
	}
}
