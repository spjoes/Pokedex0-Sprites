// This script looks at the `images` directory and generates a .scss file with
// the classes and the correct `background-position`s so that the spritesheet
// can be used for PokedexTracker. Sprites are placed by the layout package,
// which the spritesheet script shares.
package main

import (
	"bytes"
	"fmt"
	"os"

	"github.com/pokedextracker/pokesprite/pkg/classname"
	"github.com/pokedextracker/pokesprite/pkg/layout"
)

const preamble = `.pkicon {
  @include crisp-rendering();

  display: inline-block;
  background-image: url('/pokesprite.png');
  background-repeat: no-repeat;
}

`

func main() {
	sheet, err := layout.Pack("./images")
	if err != nil {
		panic(err)
	}

	var buf bytes.Buffer
	buf.WriteString(preamble)

	for _, sprite := range sheet.Sprites {
		class, err := classname.For(sprite.Name)
		if err != nil {
			panic(err)
		}
		// Due to the way background-position works, these values need to be
		// negative.
		buf.WriteString(fmt.Sprintf(
			"%s { width: %dpx; height: %dpx; background-position: %dpx %dpx; }\n",
			class, sprite.Width, sprite.Height, -sprite.X, -sprite.Y,
		))
	}

	if err := os.WriteFile("./output/pokesprite.scss", buf.Bytes(), 0644); err != nil {
		panic(err)
	}
}
