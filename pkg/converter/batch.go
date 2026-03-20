package converter

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

type DirectorySummary struct {
	Converted int
	Skipped   int
}

func ConvertDirectory(inputDir, outputDir, outputFormat string, opts Options) (DirectorySummary, error) {
	var summary DirectorySummary

	if inputDir == "" || outputDir == "" {
		return summary, fmt.Errorf("input and output directories are required")
	}

	inAbs, err := filepath.Abs(inputDir)
	if err != nil {
		return summary, fmt.Errorf("resolve input directory: %w", err)
	}
	outAbs, err := filepath.Abs(outputDir)
	if err != nil {
		return summary, fmt.Errorf("resolve output directory: %w", err)
	}
	if isNestedPath(inAbs, outAbs) {
		return summary, fmt.Errorf("output directory cannot be inside input directory")
	}

	normalizedFormat, err := normalizeOutputFormat(outputFormat)
	if err != nil {
		return summary, err
	}

	err = filepath.WalkDir(inAbs, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}

		if !isSupportedInputPath(path) {
			summary.Skipped++
			return nil
		}

		rel, err := filepath.Rel(inAbs, path)
		if err != nil {
			return fmt.Errorf("compute relative path for %q: %w", path, err)
		}

		outRel := replaceExt(rel, "."+normalizedFormat)
		outPath := filepath.Join(outAbs, outRel)

		if err := ConvertFile(path, outPath, opts); err != nil {
			return fmt.Errorf("convert %q: %w", path, err)
		}
		summary.Converted++

		return nil
	})
	if err != nil {
		return summary, err
	}

	return summary, nil
}

func normalizeOutputFormat(format string) (string, error) {
	ext := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
	switch ext {
	case "png", "jpg", "jpeg", "gif":
		return ext, nil
	default:
		return "", fmt.Errorf("unsupported format %q; supported: png, jpg, jpeg, gif", format)
	}
}

func isSupportedInputPath(path string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	switch ext {
	case "webp", "png", "jpg", "jpeg", "gif":
		return true
	default:
		return false
	}
}

func replaceExt(path, newExt string) string {
	currentExt := filepath.Ext(path)
	if currentExt == "" {
		return path + newExt
	}
	return strings.TrimSuffix(path, currentExt) + newExt
}

func isNestedPath(parent, candidate string) bool {
	rel, err := filepath.Rel(parent, candidate)
	if err != nil {
		return false
	}
	return rel != "." && rel != "" && !strings.HasPrefix(rel, "..")
}
