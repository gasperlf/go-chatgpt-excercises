package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/image/draw"
)

type ResizedImageTransformer struct {
	Width  int
	Height int
	OutDir string
}

func (r ResizedImageTransformer) Transform(ctx context.Context, input string) (string, error) {
	select {
	case <-time.After(200 * time.Millisecond):
		return ResizedImage(input, r.Width, r.Height, r.OutDir)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func ResizedImage(input string, width, height int, outDir string) (string, error) {
	//1. Open file
	file, err := os.Open(input)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	//2 . decode image
	img, _, err := image.Decode(file)
	if err != nil {
		return "", fmt.Errorf("failed to decode image: %w", err)
	}

	//3. create a blank destination image
	newRect := image.Rect(0, 0, width, height)
	newImg := image.NewRGBA(newRect)

	//4. Perform resize (High quality)
	draw.CatmullRom.Scale(newImg, newImg.Bounds(), img, img.Bounds(), draw.Over, nil)

	//5. Save image
	outPath := filepath.Join(outDir, "resized_"+filepath.Base(input))
	outFile, err := os.Create(outPath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer outFile.Close()

	err = png.Encode(outFile, newImg)
	if err != nil {
		return "", fmt.Errorf("failed to encode image: %w", err)
	}
	return outPath, nil
}
