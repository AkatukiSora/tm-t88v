package imaging

import (
	"image"
	"image/color"
	"reflect"
	"testing"
)

func TestDithering(t *testing.T) {
	t.Run("floyd-steinberg keeps deterministic 4x4 pattern", func(t *testing.T) {
		gray := image.NewGray(image.Rect(0, 0, 4, 4))
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				v := uint8(255)
				if (x+y)%2 == 0 {
					v = 0
				}
				gray.SetGray(x, y, color.Gray{Y: v})
			}
		}

		bw := DitherFloydSteinberg(gray)
		data := make([]byte, 4)
		packPalettedToRaster(data, 1, bw)

		want := []byte{0xA0, 0x50, 0xA0, 0x50}
		if !reflect.DeepEqual(data, want) {
			t.Fatalf("dithered data = %08b, want %08b", data, want)
		}
	})

	t.Run("gradient produces more black on dark side", func(t *testing.T) {
		gray := image.NewGray(image.Rect(0, 0, 16, 4))
		for y := 0; y < 4; y++ {
			for x := 0; x < 16; x++ {
				v := uint8((x * 255) / 15)
				gray.SetGray(x, y, color.Gray{Y: v})
			}
		}

		raster, err := ToRaster(gray, ConvertOptions{Dither: true})
		if err != nil {
			t.Fatalf("ToRaster() error = %v", err)
		}

		blackLeft := 0
		blackRight := 0
		for y := 0; y < raster.Height; y++ {
			for x := 0; x < raster.Width; x++ {
				idx := y*raster.Stride + (x / 8)
				isBlack := raster.Data[idx]&(1<<(7-(x%8))) != 0
				if !isBlack {
					continue
				}

				if x < raster.Width/2 {
					blackLeft++
				} else {
					blackRight++
				}
			}
		}

		if blackLeft <= blackRight {
			t.Fatalf("left-half black count = %d, right-half black count = %d; want left > right", blackLeft, blackRight)
		}

		totalBlack := blackLeft + blackRight
		if totalBlack == 0 || totalBlack == raster.Width*raster.Height {
			t.Fatalf("total black count = %d, want mixed output", totalBlack)
		}
	})
}
