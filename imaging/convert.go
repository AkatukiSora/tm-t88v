package imaging

import (
	"errors"
	"image"
	"image/color"
	"math"
)

const defaultThreshold = 128

// ConvertOptions controls image-to-raster conversion behavior.
type ConvertOptions struct {
	MaxWidth  int
	Dither    bool
	Threshold uint8
}

// Raster is a packed 1bpp image where black dots are represented as 1 bits.
//
// Data is encoded row-major and MSB first in each byte for GS v 0 compatibility.
type Raster struct {
	Width  int
	Height int
	Stride int
	Data   []byte
}

// ToRaster converts an input image into a 1bpp packed raster.
func ToRaster(src image.Image, opts ConvertOptions) (Raster, error) {
	if src == nil {
		return Raster{}, errors.New("imaging: source image is nil")
	}

	gray := toGrayOnWhite(src)
	gray = resizeGrayToMaxWidth(gray, opts.MaxWidth)

	bounds := gray.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	stride := (width + 7) / 8
	data := make([]byte, stride*height)

	if opts.Dither {
		paletted := DitherFloydSteinberg(gray)
		packPalettedToRaster(data, stride, paletted)
	} else {
		threshold := opts.Threshold
		if threshold == 0 {
			threshold = defaultThreshold
		}
		packThresholdToRaster(data, stride, gray, threshold)
	}

	return Raster{
		Width:  width,
		Height: height,
		Stride: stride,
		Data:   data,
	}, nil
}

func toGrayOnWhite(src image.Image) *image.Gray {
	bounds := src.Bounds()
	gray := image.NewGray(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA()

			composedR := r + (0xffff - a)
			composedG := g + (0xffff - a)
			composedB := b + (0xffff - a)

			r8 := uint8(composedR >> 8)
			g8 := uint8(composedG >> 8)
			b8 := uint8(composedB >> 8)

			luma := uint8((299*uint32(r8) + 587*uint32(g8) + 114*uint32(b8) + 500) / 1000)
			gray.SetGray(x, y, color.Gray{Y: luma})
		}
	}

	return gray
}

func resizeGrayToMaxWidth(src *image.Gray, maxWidth int) *image.Gray {
	if src == nil {
		return image.NewGray(image.Rect(0, 0, 0, 0))
	}

	bounds := src.Bounds()
	srcWidth := bounds.Dx()
	if maxWidth <= 0 || srcWidth <= maxWidth {
		return src
	}

	srcHeight := bounds.Dy()
	scale := float64(maxWidth) / float64(srcWidth)
	dstHeight := int(math.Round(float64(srcHeight) * scale))
	if dstHeight < 1 {
		dstHeight = 1
	}

	dst := image.NewGray(image.Rect(0, 0, maxWidth, dstHeight))

	for y := 0; y < dstHeight; y++ {
		srcY := bounds.Min.Y + (y*srcHeight)/dstHeight
		for x := 0; x < maxWidth; x++ {
			srcX := bounds.Min.X + (x*srcWidth)/maxWidth
			dst.SetGray(x, y, src.GrayAt(srcX, srcY))
		}
	}

	return dst
}

func packThresholdToRaster(dst []byte, stride int, gray *image.Gray, threshold uint8) {
	bounds := gray.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			v := gray.GrayAt(bounds.Min.X+x, bounds.Min.Y+y).Y
			if v >= threshold {
				continue
			}

			idx := y*stride + (x / 8)
			dst[idx] |= 1 << (7 - (x % 8))
		}
	}
}

func packPalettedToRaster(dst []byte, stride int, paletted *image.Paletted) {
	bounds := paletted.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if paletted.ColorIndexAt(bounds.Min.X+x, bounds.Min.Y+y) != 1 {
				continue
			}

			idx := y*stride + (x / 8)
			dst[idx] |= 1 << (7 - (x % 8))
		}
	}
}
