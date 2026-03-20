package converter

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestFormatFromPath(t *testing.T) {
	t.Parallel()

	cases := []struct {
		path    string
		want    string
		wantErr bool
	}{
		{path: "out.png", want: "png"},
		{path: "out.JPG", want: "jpg"},
		{path: "out.jpeg", want: "jpeg"},
		{path: "out.gif", want: "gif"},
		{path: "out.bmp", wantErr: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()

			got, err := FormatFromPath(tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.path)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestConvertFilePNGToJPG(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()
	input := filepath.Join(tempDir, "input.png")
	output := filepath.Join(tempDir, "output.jpg")

	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 10), G: uint8(y * 10), B: 128, A: 255})
		}
	}

	inFile, err := os.Create(input)
	if err != nil {
		t.Fatalf("create input: %v", err)
	}
	if err := png.Encode(inFile, img); err != nil {
		inFile.Close()
		t.Fatalf("encode input png: %v", err)
	}
	if err := inFile.Close(); err != nil {
		t.Fatalf("close input: %v", err)
	}

	if err := ConvertFile(input, output, Options{JPEGQuality: 85}); err != nil {
		t.Fatalf("convert file: %v", err)
	}

	info, err := os.Stat(output)
	if err != nil {
		t.Fatalf("stat output: %v", err)
	}
	if info.Size() == 0 {
		t.Fatalf("output file is empty")
	}
}
