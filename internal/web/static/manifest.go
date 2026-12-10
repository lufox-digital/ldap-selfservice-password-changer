package static

import (
	"encoding/json"
	"fmt"
	"io/fs"
)

// ManifestFile is the web app manifest's path below /static/.
const ManifestFile = "site.webmanifest"

type manifestIcon struct {
	Src   string `json:"src"`
	Sizes string `json:"sizes"`
	Type  string `json:"type"`
}

type webManifest struct {
	Name            string         `json:"name"`
	ShortName       string         `json:"short_name"`
	Icons           []manifestIcon `json:"icons"`
	ThemeColor      string         `json:"theme_color"`
	BackgroundColor string         `json:"background_color"`
	Display         string         `json:"display"`
	Orientation     string         `json:"orientation"`
}

// Manifest returns the web app manifest for a deployment shown as name, so
// the installed app carries the same name as the page and the reset email.
// The icons are the overridable PNGs, which a branding directory replaces in
// place.
func Manifest(name, themeColor string) ([]byte, error) {
	data, err := json.MarshalIndent(webManifest{
		Name:      name,
		ShortName: name,
		Icons: []manifestIcon{
			{Src: "/static/android-chrome-192x192.png", Sizes: "192x192", Type: "image/png"},
			{Src: "/static/android-chrome-512x512.png", Sizes: "512x512", Type: "image/png"},
		},
		ThemeColor:      themeColor,
		BackgroundColor: themeColor,
		Display:         "standalone",
		Orientation:     "portrait",
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode web manifest: %w", err)
	}

	return data, nil
}

// ServesOverride reports whether fsys, as returned by NewOverlay, currently
// answers name from the operator's branding directory. It applies the same
// checks as Open, so a file Open would refuse does not count.
func ServesOverride(fsys fs.FS, name string) bool {
	o, ok := fsys.(overlayFS)
	if !ok {
		return false
	}
	if _, allowed := overridableAssets[name]; !allowed {
		return false
	}

	f, ok := o.openOverride(name)
	if ok {
		_ = f.Close() //nolint:errcheck // a read-only probe; a failed close changes nothing
	}

	return ok
}
