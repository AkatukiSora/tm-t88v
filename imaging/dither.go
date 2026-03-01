package imaging

import (
	"image"
	"image/color"
	"image/draw"
)

var monochromePalette = color.Palette{color.White, color.Black}

// DitherFloydSteinberg converts a grayscale image to black/white using
// Floyd-Steinberg error diffusion.
//
// The returned paletted image uses index 1 for black and index 0 for white.
func DitherFloydSteinberg(src *image.Gray) *image.Paletted {
	if src == nil {
		return image.NewPaletted(image.Rect(0, 0, 0, 0), monochromePalette)
	}

	bounds := src.Bounds()
	dst := image.NewPaletted(bounds, monochromePalette)
	draw.FloydSteinberg.Draw(dst, bounds, src, bounds.Min)

	return dst
}
