# Pokedex0-Sprites

The Pokémon icon spritesheet for [Pokedex0](https://pokedex0.com): every
sprite in `images/`, packed into one lossless WebP, plus a CSS file that says
where each one sits. Forked from
[pokedextracker/pokesprite](https://github.com/pokedextracker/pokesprite), with
many icons from [msikma/pokesprite](https://github.com/msikma/pokesprite).

## Building

```sh
task build
```

That runs three scripts, which you can also run on their own:

- `trim` trims excess transparency off every image in `images/`, in place, so
  sprites can be centered on their content.
- `spritesheet` packs the images into `output/pokesprite.webp`: rows of
  similar-height sprites with a 2px transparent gap around each, in a roughly
  square sheet, so little of it is empty space (browsers decode the whole
  sheet into memory).
- `css` writes `output/pokesprite.css`. It gives `.pkicon` the sheet's size
  (`--sheet-w`, `--sheet-h`) and each sprite its size and place on the sheet
  (`--w`, `--h`, `--x`, `--y`, in pixels). It only sets custom properties, so
  the site decides how to draw and scale sprites.

Then import the output into the website, which checks the two files agree:

```sh
npm run sprites:import -- <path to this repo>/output
```

## Adding sprites

Name each PNG `<dex number>[-shiny][-<form>].png`, with the dex number padded
to at least three digits, for example `025.png`, `025-shiny.png` or
`026-shiny-alola.png`. The form becomes the CSS class
`form-<form>`. Then run `task build`.

## Setup

You need [Go](https://go.dev/dl/) 1.22 or newer, [Task](https://taskfile.dev/installation/)
and `cwebp` from libwebp:

- macOS: `brew install webp`
- Linux: `sudo apt-get install webp`
- Windows: `winget install --id Google.Libwebp -e`

## Sprite credits

The Pokémon Legends: Z-A Mega icons are from
[Pokemon Legends ZA Icon Sprites (3DS Style)](https://www.deviantart.com/ezerart/art/Pokemon-Legends-ZA-Icon-Sprites-3DS-Style-1250791936)
by **Ezerart / Flea_Alex**.
