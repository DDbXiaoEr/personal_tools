package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input := flag.String("i", "", "input docx file")
	output := flag.String("o", "", "output markdown file (default: <input>.md)")
	imagesDir := flag.String("images-dir", "images", "directory to save extracted images, relative to output file")
	noImages := flag.Bool("no-images", false, "skip image extraction, keep alt text only")
	flag.Parse()

	if *input == "" {
		if flag.NArg() > 0 {
			*input = flag.Arg(0)
		} else {
			fmt.Fprintln(os.Stderr, "usage: docx2markdown -i input.docx [-o output.md] [-images-dir images] [-no-images]")
			os.Exit(1)
		}
	}

	if *output == "" {
		ext := filepath.Ext(*input)
		*output = strings.TrimSuffix(*input, ext) + ".md"
	}

	opts := Options{
		ImagesDir: *imagesDir,
		NoImages:  *noImages,
	}

	images, err := ConvertFile(*input, *output, opts)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("generated: %s", *output)
	if images > 0 {
		fmt.Printf(" (extracted %d images to %s)", images, *imagesDir)
	}
	fmt.Println()
}
