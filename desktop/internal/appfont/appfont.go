// Package appfont registers the Inter faces the app ships for Windows and
// Linux, where macOS's system font is not there to fall back to.
package appfont

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

// Family is the name the app's styles ask for (see ui.theme.fontFamily).
const Family = "Inter"

// files are the weights the UI uses: body text, controls, and headings.
var files = []string{"Inter-Regular.ttf", "Inter-Medium.ttf", "Inter-SemiBold.ttf"}

// Register adds the bundled Inter faces to MyGo's text under Family, from
// <resourcesDir>/fonts. It returns the first error, but a missing or
// unreadable face does not stop the others: the app still runs with the
// system UI font, so a broken resource is a warning, not a crash.
func Register(resourcesDir string) error {
	if resourcesDir == "" {
		return fmt.Errorf("appfont: no resource directory")
	}
	var firstErr error
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(resourcesDir, "fonts", name))
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if err := ui.RegisterFont(data, Family); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("appfont: %s: %w", name, err)
		}
	}
	return firstErr
}
