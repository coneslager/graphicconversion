package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/coneslager/graphicconversion/pkg/converter"
)

func main() {
	in := flag.String("in", "", "path to source image")
	out := flag.String("out", "", "path to destination image")
	inDir := flag.String("in-dir", "", "path to source directory containing images")
	outDir := flag.String("out-dir", "", "path to destination directory")
	format := flag.String("format", "jpg", "output format for directory mode: png, jpg, jpeg, gif")
	quality := flag.Int("quality", 90, "JPEG quality (1-100), used only when output is .jpg/.jpeg")
	flag.Parse()

	opts := converter.Options{JPEGQuality: *quality}

	if *inDir != "" || *outDir != "" {
		if *inDir == "" || *outDir == "" {
			fmt.Fprintln(os.Stderr, "directory mode requires both -in-dir and -out-dir")
			os.Exit(2)
		}
		if *in != "" || *out != "" {
			fmt.Fprintln(os.Stderr, "do not mix file mode (-in/-out) with directory mode (-in-dir/-out-dir)")
			os.Exit(2)
		}

		summary, err := converter.ConvertDirectory(*inDir, *outDir, *format, opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "directory conversion failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("converted %d images into %s (skipped %d non-image files)\n", summary.Converted, *outDir, summary.Skipped)
		return
	}

	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: graphicconversion -in <source> -out <destination> [-quality 1-100]")
		fmt.Fprintln(os.Stderr, "   or: graphicconversion -in-dir <sourceDir> -out-dir <destinationDir> [-format jpg] [-quality 1-100]")
		os.Exit(2)
	}

	if err := converter.ConvertFile(*in, *out, opts); err != nil {
		fmt.Fprintf(os.Stderr, "conversion failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("converted %s -> %s\n", *in, *out)
}
