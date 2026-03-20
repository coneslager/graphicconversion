package converter

import (
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"
)

type Options struct {
	JPEGQuality int
}

func ConvertFile(inputPath, outputPath string, opts Options) error {
	if inputPath == "" || outputPath == "" {
		return fmt.Errorf("input and output paths are required")
	}

	inFile, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer inFile.Close()

	img, _, err := image.Decode(inFile)
	if err != nil {
		return fmt.Errorf("decode input image: %w", err)
	}

	outFormat, err := FormatFromPath(outputPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil && filepath.Dir(outputPath) != "." {
		return fmt.Errorf("create output directory: %w", err)
	}

	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer outFile.Close()

	switch outFormat {
	case "png":
		if err := png.Encode(outFile, img); err != nil {
			return fmt.Errorf("encode png: %w", err)
		}
	case "jpg", "jpeg":
		quality := opts.JPEGQuality
		if quality == 0 {
			quality = 90
		}
		if quality < 1 || quality > 100 {
			return fmt.Errorf("jpeg quality must be between 1 and 100")
		}

		if err := jpeg.Encode(outFile, img, &jpeg.Options{Quality: quality}); err != nil {
			return fmt.Errorf("encode jpeg: %w", err)
		}
	case "gif":
		if err := gifEncode(outFile, img); err != nil {
			return fmt.Errorf("encode gif: %w", err)
		}
	default:
		return fmt.Errorf("unsupported output format: %s", outFormat)
	}

	return nil
}

func FormatFromPath(path string) (string, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif":
		return ext, nil
	default:
		return "", fmt.Errorf("unsupported output extension %q; supported: .png, .jpg, .jpeg, .gif", filepath.Ext(path))
	}
}

func gifEncode(out *os.File, img image.Image) error {
	return gifEncodeToWriter(out, img)
}
