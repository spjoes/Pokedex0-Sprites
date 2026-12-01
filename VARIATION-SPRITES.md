# Variation sprite identities

The 2026-09-10 additions were created and supplied by the repository owner.
Original files remain in `Downloads/sprites/trimmed`; copies were named for
the sprite generator and added to `Pokedex0-Sprites/images`.

| Form | Regular filename | Shiny filename |
| --- | --- | --- |
| Squawkabilly — Green Plumage | `931-green.png` | `931-shiny-green.png` |
| Squawkabilly — Blue Plumage | `931-blue.png` | `931-shiny-blue.png` |
| Squawkabilly — White Plumage | `931-white.png` | `931-shiny-white.png` |
| Squawkabilly — Yellow Plumage | `931-yellow.png` | `931-shiny-yellow.png` |
| Zygarde — 10% Forme | `718-10-percent.png` | Not supplied: `718-shiny-10-percent.png` |
| Zygarde — 50% Forme | `718-50-percent.png` | `718-shiny-50-percent.png` |
| Oricorio — Baile Style | `741-baile.png` | `741-shiny-baile.png` |
| Oricorio — Pa'u Style | `741-pau.png` | Not supplied: `741-shiny-pau.png` |
| Oricorio — Pom-Pom Style | `741-pom-pom.png` | Not supplied: `741-shiny-pom-pom.png` |
| Oricorio — Sensu Style | `741-sensu.png` | Not supplied: `741-shiny-sensu.png` |
| Lycanroc — Dusk Form | `745-dusk.png` | Not supplied: `745-shiny-dusk.png` |
| Lycanroc — Midnight Form | `745-midnight.png` | Not supplied: `745-shiny-midnight.png` |
| Lycanroc — Midday Form | `745-midday.png` | `745-shiny-midday.png` |
| Zarude — Dada Form (already present) | `893-special.png` | `893-shiny-special.png` |
| Paldean Tauros — Combat Breed (existing art) | `128-paldean-combat.png` | `128-shiny-paldean-combat.png` |
| Paldean Tauros — Aqua Breed | `128-paldean-aqua.png` | `128-shiny-paldean-aqua.png` |
| Paldean Tauros — Blaze Breed | `128-paldean-blaze.png` | `128-shiny-paldean-blaze.png` |
| Maushold — Family of Three (existing art, owner-confirmed) | `925-family-of-three.png` | `925-shiny-family-of-three.png` |
| Maushold — Family of Four | `925-family-of-four.png` | `925-shiny-family-of-four.png` |

The `-shiny` segment precedes the form suffix. The CSS generator uses the
suffix verbatim; the website's species-aware form resolver must select that
same suffix. Generic database types such as `plumage`, `style`, `forme`, and
`special` do not identify the correct artwork by themselves.

The existing art for Green Plumage Squawkabilly, 50% Zygarde, Baile Oricorio,
and Midday Lycanroc now has explicit regular/shiny form filenames. The eight
unsuffixed originals remain compatibility defaults for species-level cards;
selecting a named form uses its explicit suffix. These are eight named aliases
of existing art in addition to the 12 newly supplied assets.
Zygarde's Power Construct and ordinary
ability variants share artwork for the same percentage without sharing
collection IDs. Mega Zygarde continues to use `718-mega.png`.

Dada Zarude's source filenames and atlas entries were already correct. The
website lacked the `special` lookup for that species, which caused it to
request ordinary Zarude. The fix maps the existing Dada identity explicitly;
no renaming or collection-data migration is needed.

The supplied Primal Kyogre and Groudon files differ from the existing art.
The owner requested keeping both existing Primal sprites. Neither was replaced.

The later Tauros/Maushold import adds six supplied regular/shiny sprites and four
aliases of existing regular/shiny artwork. Combat Breed aliases preserve
`128-paldean.png` and `128-shiny-paldean.png`. The owner identified the existing
`925.png` artwork as Family of Three; that file and its shiny counterpart are
preserved and copied to explicit Family of Three filenames. Family of Four
uses the newly supplied regular and shiny images. All three Paldean breeds and
both Maushold families have complete regular/shiny coverage.
The original unsuffixed Maushold files remain
compatibility defaults; named family entries now select their own artwork.
No collection IDs or primary-form metadata change.

For the six forms without shiny artwork, the renderer keeps the correct form
and displays its regular artwork, consistent with the existing sprite fallback.
No shiny colors are generated or inferred.
