// Package classname turns an image's filename into the CSS selector the
// stylesheets give it, so the css and scss scripts name sprites the same way.
package classname

import (
	"regexp"

	"github.com/pkg/errors"
)

var nameRE = regexp.MustCompile(`^(\d+)(-shiny)?(?:-(.+))?\.png$`)

// For returns the selector for an image, for example 025-shiny-alola-cap.png
// becomes .pkicon.pkicon-025.form-alola-cap.color-shiny.
func For(name string) (string, error) {
	if name == "love-ball.png" {
		return ".pkicon.pkicon-ball-love", nil
	}

	matches := nameRE.FindStringSubmatch(name)
	if matches == nil {
		return "", errors.Errorf("unexpected image name: %s", name)
	}

	class := ".pkicon.pkicon-" + matches[1]
	if form := matches[3]; form != "" {
		class += ".form-" + form
	}
	if matches[2] != "" {
		class += ".color-shiny"
	}
	return class, nil
}
