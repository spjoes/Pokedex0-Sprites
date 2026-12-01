// Package layout decides where every image in the `images` directory sits on
// the spritesheet. The spritesheet, css and scss scripts all use it, so the
// sheet and the stylesheets that point into it can't disagree.
package layout

import (
	"image"
	_ "image/png" // Registers the PNG decoder for image.DecodeConfig.
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/pkg/errors"
)

// Gutter is the transparent space kept around every sprite. When a sprite is
// drawn enlarged, the browser can sample a pixel or two past its edge; the
// gutter makes sure what it finds there is transparent, not a neighbor.
const Gutter = 2

// Sprite is one image and where it sits on the sheet.
type Sprite struct {
	Name   string
	X      int
	Y      int
	Width  int
	Height int
}

// Sheet is the whole spritesheet: its size and every sprite on it.
type Sheet struct {
	Width   int
	Height  int
	Sprites []Sprite
}

// Pack reads every PNG in dir and packs them into rows ("shelves"), tallest
// first, so sprites of a similar height share a row and little of the sheet
// is left empty. Browsers decode the whole sheet into memory, so empty space
// costs memory even though it compresses well. The result is the same for
// the same images, and Sprites is sorted by name.
func Pack(dir string) (Sheet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Sheet{}, err
	}

	var sprites []Sprite
	area := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".png" {
			continue
		}
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return Sheet{}, err
		}
		config, _, err := image.DecodeConfig(file)
		file.Close()
		if err != nil {
			return Sheet{}, errors.Wrapf(err, "image decode: %s", name)
		}
		sprites = append(sprites, Sprite{Name: name, Width: config.Width, Height: config.Height})
		area += (config.Width + Gutter) * (config.Height + Gutter)
	}
	if len(sprites) == 0 {
		return Sheet{}, errors.Errorf("no PNG images in %s", dir)
	}

	// Aim for a roughly square sheet: browsers and phones handle those best.
	width := int(math.Ceil(math.Sqrt(float64(area))/16)) * 16
	for _, sprite := range sprites {
		if sprite.Width > width {
			width = sprite.Width
		}
	}

	order := make([]int, len(sprites))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		sa, sb := sprites[order[a]], sprites[order[b]]
		if sa.Height != sb.Height {
			return sa.Height > sb.Height
		}
		if sa.Width != sb.Width {
			return sa.Width > sb.Width
		}
		return sa.Name < sb.Name
	})

	x, y, rowHeight, sheetWidth := 0, 0, 0, 0
	for _, i := range order {
		sprite := &sprites[i]
		if x > 0 && x+sprite.Width > width {
			x = 0
			y += rowHeight + Gutter
			rowHeight = 0
		}
		sprite.X = x
		sprite.Y = y
		x += sprite.Width + Gutter
		if sprite.Height > rowHeight {
			rowHeight = sprite.Height
		}
		if sprite.X+sprite.Width > sheetWidth {
			sheetWidth = sprite.X + sprite.Width
		}
	}

	sort.Slice(sprites, func(a, b int) bool { return sprites[a].Name < sprites[b].Name })
	return Sheet{Width: sheetWidth, Height: y + rowHeight, Sprites: sprites}, nil
}
