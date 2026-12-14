package file

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"path/filepath"
	"strings"

	"github.com/deepteams/webp"
)

const (
	// DefaultImageMaxDim batas dimensi terpanjang untuk foto/lampiran umum (px).
	DefaultImageMaxDim = 1600
	// DefaultAvatarMaxDim batas dimensi terpanjang untuk upload gambar/logo/avatar (px).
	DefaultAvatarMaxDim = 1200
	// DefaultWebPQuality kualitas kompresi lossy WebP (0-100).
	DefaultWebPQuality float32 = 80
)

// compressImageToWebP mendekode gambar (JPEG/PNG/WebP), mengecilkan ukuran bila
// melebihi maxDim (menjaga rasio aspek & channel alpha), lalu mengompres ke WebP.
func compressImageToWebP(r io.Reader, maxDim int, quality float32) ([]byte, int, int, error) {
	img, _, err := image.Decode(r)
	if err != nil {
		return nil, 0, 0, fmt.Errorf("gagal decode gambar: %w", err)
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, 0, 0, fmt.Errorf("dimensi gambar tidak valid")
	}

	if maxDim > 0 && (w > maxDim || h > maxDim) {
		img = resizeBilinear(img, maxDim)
		bounds = img.Bounds()
		w = bounds.Dx()
		h = bounds.Dy()
	}

	var buf bytes.Buffer
	opts := &webp.EncoderOptions{
		Quality:  quality,
		Lossless: false,
	}
	if err := webp.Encode(&buf, img, opts); err != nil {
		return nil, 0, 0, fmt.Errorf("gagal encode ke webp: %w", err)
	}

	return buf.Bytes(), w, h, nil
}

// replaceExtWithWebP mengganti ekstensi nama file menjadi .webp untuk penyimpanan.
func replaceExtWithWebP(filename string) string {
	base := filepath.Base(filename)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	if stem == "" {
		stem = "image"
	}
	return stem + ".webp"
}

// resizeBilinear melakukan downscale proporsional pure-Go sambil mempertahankan alpha.
func resizeBilinear(src image.Image, maxDim int) image.Image {
	sb := src.Bounds()
	sw := sb.Dx()
	sh := sb.Dy()

	scale := float64(maxDim) / float64(sw)
	if sh > sw {
		scale = float64(maxDim) / float64(sh)
	}
	if scale >= 1.0 {
		return src
	}

	dw := int(math.Max(1, math.Round(float64(sw)*scale)))
	dh := int(math.Max(1, math.Round(float64(sh)*scale)))
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))

	xRatio := float64(sw-1) / math.Max(1, float64(dw-1))
	yRatio := float64(sh-1) / math.Max(1, float64(dh-1))

	for y := 0; y < dh; y++ {
		gy := float64(y) * yRatio
		y0 := int(math.Floor(gy))
		y1 := y0 + 1
		if y1 >= sh {
			y1 = sh - 1
		}
		wy := gy - float64(y0)

		for x := 0; x < dw; x++ {
			gx := float64(x) * xRatio
			x0 := int(math.Floor(gx))
			x1 := x0 + 1
			if x1 >= sw {
				x1 = sw - 1
			}
			wx := gx - float64(x0)

			c00 := color.NRGBAModel.Convert(src.At(sb.Min.X+x0, sb.Min.Y+y0)).(color.NRGBA)
			c10 := color.NRGBAModel.Convert(src.At(sb.Min.X+x1, sb.Min.Y+y0)).(color.NRGBA)
			c01 := color.NRGBAModel.Convert(src.At(sb.Min.X+x0, sb.Min.Y+y1)).(color.NRGBA)
			c11 := color.NRGBAModel.Convert(src.At(sb.Min.X+x1, sb.Min.Y+y1)).(color.NRGBA)

			dst.SetNRGBA(x, y, color.NRGBA{
				R: bilerpByte(c00.R, c10.R, c01.R, c11.R, wx, wy),
				G: bilerpByte(c00.G, c10.G, c01.G, c11.G, wx, wy),
				B: bilerpByte(c00.B, c10.B, c01.B, c11.B, wx, wy),
				A: bilerpByte(c00.A, c10.A, c01.A, c11.A, wx, wy),
			})
		}
	}

	return dst
}

func bilerpByte(c00, c10, c01, c11 uint8, wx, wy float64) uint8 {
	top := float64(c00)*(1-wx) + float64(c10)*wx
	bot := float64(c01)*(1-wx) + float64(c11)*wx
	val := top*(1-wy) + bot*wy
	if val < 0 {
		return 0
	}
	if val > 255 {
		return 255
	}
	return uint8(math.Round(val))
}
