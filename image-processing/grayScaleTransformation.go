package main

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

type GrayScaleTransformer struct {
	OutDir string
}

func (g GrayScaleTransformer) Transform(ctx context.Context, path string) (string, error) {
	// 1. Open the file
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	// 2. Decode the PNG
	img, _, err := image.Decode(file)
	if err != nil {
		return "", fmt.Errorf("decode error: %w", err)
	}

	// 3. Create a new Grayscale image bounds
	bounds := img.Bounds()
	grayImg := image.NewGray(bounds)

	// 4. Convert pixels to Grayscale
	// We use a simple loop here, but Go's 'draw' package can also do this.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			// .At() returns the color, .Set() converts it to Gray automatically
			grayImg.Set(x, y, img.At(x, y))
		}
	}

	// 5. Save the result
	outPath := filepath.Join(g.OutDir, "gray_"+filepath.Base(path))
	outFile, err := os.Create(outPath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	err = png.Encode(outFile, grayImg)
	return outPath, err
}
