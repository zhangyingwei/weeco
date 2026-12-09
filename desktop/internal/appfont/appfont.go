// Package appfont registers the fonts the app ships, so the installed App
// never falls back to a system face that another machine may not have or
// that an OS update may change. English uses Inter, Chinese uses Noto Sans
// SC, and paths and commands use JetBrains Mono.
package appfont

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"
)

const (
	// LatinFamily is the English and numeric face.
	LatinFamily = "Inter"
	// CJKFamily is the Chinese face.
	CJKFamily = "Noto Sans SC"
	// MonoFamily is the monospaced face, with Noto after it for any Chinese
	// that appears in a path or command.
	MonoFamily = "JetBrains Mono, Noto Sans SC"
	// SansFamily is the UI family list: Latin first, Chinese from the
	// cascade when Inter has no glyph.
	SansFamily = LatinFamily + ", " + CJKFamily
)

// faces are the fonts the App packages. Noto Sans SC is a variable face,
// so one file supplies every UI weight; Inter ships the three weights the
// controls use.
var faces = []struct {
	file   string
	family string
}{
	{"Inter-Regular.ttf", LatinFamily},
	{"Inter-Medium.ttf", LatinFamily},
	{"Inter-SemiBold.ttf", LatinFamily},
	{"NotoSansSC-Variable.ttf", CJKFamily},
	{"JetBrainsMono-Regular.ttf", "JetBrains Mono"},
}

// Register adds the bundled faces to MyGo's text under their family names,
// from <resourcesDir>/fonts. A missing or unreadable face is an error: the
// App must not silently draw with a system font instead.
func Register(resourcesDir string) error {
	if resourcesDir == "" {
		return fmt.Errorf("appfont: no resource directory")
	}
	for _, face := range faces {
		data, err := os.ReadFile(filepath.Join(resourcesDir, "fonts", face.file))
		if err != nil {
			return fmt.Errorf("appfont: %s: %w", face.file, err)
		}
		if err := ui.RegisterFont(data, face.family); err != nil {
			return fmt.Errorf("appfont: %s: %w", face.file, err)
		}
	}
	return nil
}
