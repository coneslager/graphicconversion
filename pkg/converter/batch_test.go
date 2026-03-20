package converter

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeOutputFormat(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "jpg", want: "jpg"},
		{in: ".jpeg", want: "jpeg"},
		{in: "PNG", want: "png"},
		{in: "bmp", wantErr: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()

			got, err := normalizeOutputFormat(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.in)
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

func TestConvertDirectory(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	inDir := filepath.Join(base, "in")
	outDir := filepath.Join(base, "out")
	if err := os.MkdirAll(filepath.Join(inDir, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir inDir: %v", err)
	}

	if err := writePNG(filepath.Join(inDir, "a.png")); err != nil {
		t.Fatalf("write a.png: %v", err)
	}
	if err := writePNG(filepath.Join(inDir, "nested", "b.png")); err != nil {
		t.Fatalf("write nested b.png: %v", err)
	}
	if err := os.WriteFile(filepath.Join(inDir, "note.txt"), []byte("skip me"), 0o644); err != nil {
		t.Fatalf("write note.txt: %v", err)
	}

	summary, err := ConvertDirectory(inDir, outDir, "jpg", Options{JPEGQuality: 80})
	if err != nil {
		t.Fatalf("ConvertDirectory failed: %v", err)
	}

	if summary.Converted != 2 {
		t.Fatalf("converted %d, want 2", summary.Converted)
	}
	if summary.Skipped != 1 {
		t.Fatalf("skipped %d, want 1", summary.Skipped)
	}

	if _, err := os.Stat(filepath.Join(outDir, "a.jpg")); err != nil {
		t.Fatalf("missing output a.jpg: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "nested", "b.jpg")); err != nil {
		t.Fatalf("missing output nested b.jpg: %v", err)
	}
}

func TestConvertDirectoryRejectsNestedOutput(t *testing.T) {
	t.Parallel()

	base := t.TempDir()
	inDir := filepath.Join(base, "in")
	outDir := filepath.Join(inDir, "converted")
	if err := os.MkdirAll(inDir, 0o755); err != nil {
		t.Fatalf("mkdir inDir: %v", err)
	}
	if err := writePNG(filepath.Join(inDir, "a.png")); err != nil {
		t.Fatalf("write a.png: %v", err)
	}

	_, err := ConvertDirectory(inDir, outDir, "jpg", Options{JPEGQuality: 80})
	if err == nil {
		t.Fatalf("expected error for nested output directory")
	}
}

func writePNG(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: uint8(20 * x), G: uint8(20 * y), B: 200, A: 255})
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	return png.Encode(f, img)
}
