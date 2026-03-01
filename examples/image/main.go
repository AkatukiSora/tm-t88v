package main

import (
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"os"

	"github.com/AkatukiSora/tm-t88v"
	"github.com/AkatukiSora/tm-t88v/escpos"
	"github.com/AkatukiSora/tm-t88v/imaging"
)

const defaultDevicePath = "/dev/usb/lp0"

func main() {
	// Parse args: image path is required, device path is optional.
	devicePath := defaultDevicePath
	var imagePath string

	switch len(os.Args) {
	case 2:
		imagePath = os.Args[1]
	case 3:
		devicePath = os.Args[1]
		imagePath = os.Args[2]
	default:
		log.Fatalf("usage: %s [device-path] <image-file>", os.Args[0])
	}

	// Decode the image before opening the printer so errors are immediate.
	img, err := decodeImage(imagePath)
	if err != nil {
		log.Fatal(err)
	}

	// Open and close the printer connection.
	p, err := tmt88v.Open(devicePath)
	if err != nil {
		log.Fatalf("open printer %q: %v", devicePath, err)
	}
	defer func() {
		if closeErr := p.Close(); closeErr != nil {
			log.Printf("close printer: %v", closeErr)
		}
	}()

	// Initialize printer, convert image to raster, and print it.
	if err := p.Init(); err != nil {
		log.Fatalf("initialize printer: %v", err)
	}
	raster, err := imaging.ToRaster(img, imaging.ConvertOptions{})
	if err != nil {
		log.Fatalf("convert image to raster: %v", err)
	}
	if err := p.PrintImageFromRaster(raster, escpos.ImageModeNormal); err != nil {
		log.Fatalf("print image raster: %v", err)
	}

	// Feed and flush to ensure output is sent.
	if err := p.Feed(2); err != nil {
		log.Fatalf("feed paper: %v", err)
	}
	if err := p.Flush(); err != nil {
		log.Fatalf("flush printer: %v", err)
	}
}

func decodeImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open image file %q: %w", path, err)
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode image file %q failed: %w", path, err)
	}
	if format == "" {
		return nil, fmt.Errorf("decode image file %q failed: unknown image format", path)
	}

	return img, nil
}
