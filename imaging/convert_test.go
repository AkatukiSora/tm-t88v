package imaging

import (
	"image"
	"image/color"
	"reflect"
	"testing"
)

func TestToRaster(t *testing.T) {
	t.Run("threshold with alpha composition", func(t *testing.T) {
		img := image.NewNRGBA(image.Rect(0, 0, 4, 4))

		set := func(x, y int, c color.NRGBA) {
			img.SetNRGBA(x, y, c)
		}

		set(0, 0, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(1, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		set(2, 0, color.NRGBA{R: 0, G: 0, B: 0, A: 0})
		set(3, 0, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

		set(0, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		set(1, 1, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(2, 1, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(3, 1, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

		set(0, 2, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(1, 2, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(2, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		set(3, 2, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

		set(0, 3, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		set(1, 3, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
		set(2, 3, color.NRGBA{R: 0, G: 0, B: 0, A: 255})
		set(3, 3, color.NRGBA{R: 0, G: 0, B: 0, A: 255})

		raster, err := ToRaster(img, ConvertOptions{Threshold: 128})
		if err != nil {
			t.Fatalf("ToRaster() error = %v", err)
		}

		if raster.Width != 4 {
			t.Fatalf("Width = %d, want 4", raster.Width)
		}
		if raster.Height != 4 {
			t.Fatalf("Height = %d, want 4", raster.Height)
		}
		if raster.Stride != 1 {
			t.Fatalf("Stride = %d, want 1", raster.Stride)
		}

		want := []byte{0x80, 0x60, 0xC0, 0x30}
		if !reflect.DeepEqual(raster.Data, want) {
			t.Fatalf("Data = %08b, want %08b", raster.Data, want)
		}
	})

	t.Run("resizes to max width before packing", func(t *testing.T) {
		img := image.NewGray(image.Rect(0, 0, 8, 2))
		for y := 0; y < 2; y++ {
			for x := 0; x < 8; x++ {
				v := uint8(255)
				if x < 4 {
					v = 0
				}
				img.SetGray(x, y, color.Gray{Y: v})
			}
		}

		raster, err := ToRaster(img, ConvertOptions{Threshold: 128, MaxWidth: 4})
		if err != nil {
			t.Fatalf("ToRaster() error = %v", err)
		}

		if raster.Width != 4 {
			t.Fatalf("Width = %d, want 4", raster.Width)
		}
		if raster.Height != 1 {
			t.Fatalf("Height = %d, want 1", raster.Height)
		}

		want := []byte{0xC0}
		if !reflect.DeepEqual(raster.Data, want) {
			t.Fatalf("Data = %08b, want %08b", raster.Data, want)
		}
	})
}
