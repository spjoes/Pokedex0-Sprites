// This script looks at the `images` directory and generates a plain .css file
// describing where every sprite sits on the spritesheet. It only sets custom
// properties, so the consuming application decides how sprites are drawn and
// at what size:
//
//   - `.pkicon` gets --sheet-w and --sheet-h, the sheet's size in pixels.
//   - each sprite's rule gets --w and --h (its size) and --x and --y (its
//     top-left corner on the sheet), all in pixels without units.
//
// Drawn at 1x, a sprite is --w by --h pixels with a background-position of
// -x -y. Drawn at scale s, multiply everything (the sheet's size too, as
// background-size) by s. Scaling this way, rather than with a transform,
// keeps upscaled pixel art crisp in every browser.
//
// Usage:
//
//	task css (or task build, which runs every step)
package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/spjoes/Pokedex0-Sprites/pkg/classname"
	"github.com/spjoes/Pokedex0-Sprites/pkg/layout"
)

const preamble = `/* Auto-generated — do not edit manually */

`

func main() {
	sheet, err := layout.Pack("./images")
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer
	buf.WriteString(preamble)
	buf.WriteString(fmt.Sprintf(".pkicon { --sheet-w: %d; --sheet-h: %d; }\n", sheet.Width, sheet.Height))

	for _, sprite := range sheet.Sprites {
		class, err := classname.For(sprite.Name)
		if err != nil {
			panic(err)
		}
		buf.WriteString(fmt.Sprintf(
			"%s { --w: %d; --h: %d; --x: %d; --y: %d; }\n",
			class, sprite.Width, sprite.Height, sprite.X, sprite.Y,
		))
	}

	if err := os.WriteFile("./output/pokesprite.css", buf.Bytes(), 0644); err != nil {
		panic(err)
	}

	fmt.Println("Successfully generated output/pokesprite.css")
}
