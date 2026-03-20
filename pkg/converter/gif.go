package converter

import (
	"fmt"
	"image"
	"image/color/palette"
	"image/draw"
	"image/gif"
	"io"
)

func gifEncodeToWriter(w io.Writer, img image.Image) error {
	bounds := img.Bounds()
	paletted := image.NewPaletted(bounds, palette.Plan9)
	draw.FloydSteinberg.Draw(paletted, bounds, img, bounds.Min)

	if err := gif.Encode(w, paletted, nil); err != nil {
		return fmt.Errorf("gif encode: %w", err)
	}

	return nil
}
