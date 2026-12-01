// This script looks at the `images` directory and stitches all the images into
// a single spritesheet, placed by the layout package (which the css and scss
// scripts share). If there are new images copied from
// https://github.com/msikma/pokesprite that are not in the `images` directory,
// you should run the `rename` script first. It writes a PNG by default, or a
// lossless WebP with `-format webp`.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/pokedextracker/pokesprite/pkg/layout"
)

var progressLineLen = 0

func main() {
	format := flag.String("format", "png", "output format: png or webp")
	flag.Parse()

	sheet, err := layout.Pack("./images")
	if err != nil {
		panic(err)
	}

	rgba := image.NewRGBA(image.Rect(0, 0, sheet.Width, sheet.Height))

	total := len(sheet.Sprites)
	printProgress(0, total, "starting")
	for i, sprite := range sheet.Sprites {
		if err := drawImage(rgba, sprite); err != nil {
			panic(err)
		}
		printProgress(i+1, total, sprite.Name)
	}
	fmt.Println()

	outputPath := getOutputPath(*format)
	fmt.Printf("Preparing to encode %s (%dx%d)\n", outputPath, sheet.Width, sheet.Height)

	switch strings.ToLower(*format) {
	case "png":
		err = withSpinner("Encoding PNG", func() error {
			out, err := os.Create(outputPath)
			if err != nil {
				return err
			}
			defer out.Close()

			encoder := png.Encoder{CompressionLevel: png.BestCompression}
			return encoder.Encode(out, rgba)
		})
	case "webp":
		err = encodeWebP(rgba, outputPath)
	default:
		err = fmt.Errorf("unsupported format %q, expected png or webp", *format)
	}

	if err != nil {
		panic(err)
	}
}

func getOutputPath(format string) string {
	switch strings.ToLower(format) {
	case "webp":
		return "./output/pokesprite.webp"
	default:
		return "./output/pokesprite.png"
	}
}

func encodeWebP(rgba image.Image, outputPath string) error {
	if _, err := exec.LookPath("cwebp"); err != nil {
		return fmt.Errorf("cwebp not found in PATH; install libwebp/cwebp to enable -format webp")
	}

	// cwebp only accepts image files as input, so encode a temporary PNG first.
	tempPNG, err := os.CreateTemp("./output", "pokesprite-*.png")
	if err != nil {
		return err
	}

	tempPath := tempPNG.Name()
	defer os.Remove(tempPath)

	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(tempPNG, rgba); err != nil {
		tempPNG.Close()
		return err
	}
	if err := tempPNG.Close(); err != nil {
		return err
	}

	cmd := exec.Command("cwebp", "-lossless", "-z", "9", "-progress", tempPath, "-o", outputPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := withSpinner("Encoding WebP", cmd.Run); err != nil {
		return fmt.Errorf("cwebp failed: %w", err)
	}

	return nil
}

func printProgress(current, total int, name string) {
	if total <= 0 {
		return
	}
	percent := int(math.Round((float64(current) / float64(total)) * 100))
	if percent > 100 {
		percent = 100
	}
	line := fmt.Sprintf("Drawing sprites: %d/%d (%d%%) - %s", current, total, percent, name)
	if len(line) < progressLineLen {
		line += strings.Repeat(" ", progressLineLen-len(line))
	}
	progressLineLen = len(line)
	fmt.Printf("\r%s", line)
}

func withSpinner(label string, fn func() error) error {
	done := make(chan error, 1)
	start := time.Now()
	frames := []string{"|", "/", "-", "\\"}

	go func() {
		done <- fn()
	}()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	i := 0

	for {
		select {
		case err := <-done:
			elapsed := time.Since(start).Round(time.Second)
			if err != nil {
				fmt.Printf("\r%s failed (%s)                        \n", label, elapsed)
				return err
			}
			fmt.Printf("\r%s complete (%s)                      \n", label, elapsed)
			return nil
		case <-ticker.C:
			elapsed := time.Since(start).Round(time.Second)
			fmt.Printf("\r%s %s (%s)", label, frames[i%len(frames)], elapsed)
			i++
		}
	}
}

func drawImage(rgba draw.Image, sprite layout.Sprite) error {
	file, err := os.Open("./images/" + sprite.Name)
	if err != nil {
		return err
	}
	defer file.Close()
	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	rect := image.Rect(sprite.X, sprite.Y, sprite.X+sprite.Width, sprite.Y+sprite.Height)
	draw.Draw(rgba, rect, img, img.Bounds().Min, draw.Src)

	return nil
}
