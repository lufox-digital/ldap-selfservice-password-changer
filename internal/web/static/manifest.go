package static

import (
	"encoding/json"
	"fmt"
	"io"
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

// ReadOverride returns the content of name from the operator's branding
// directory when fsys, as returned by NewOverlay, currently serves it. It
// applies the same checks as Open, so a file Open would refuse does not count,
// and it reads at most MaxOverrideBytes: a file that grew past the cap after
// the check is refused rather than read whole. Checking and reading through
// one open keeps the file from changing between the two.
func ReadOverride(fsys fs.FS, name string) ([]byte, bool) {
	o, ok := fsys.(overlayFS)
	if !ok {
		return nil, false
	}
	if _, allowed := overridableAssets[name]; !allowed {
		return nil, false
	}

	f, ok := o.openOverride(name)
	if !ok {
		return nil, false
	}
	defer func() { _ = f.Close() }() //nolint:errcheck // read-only; a failed close changes nothing

	data, err := io.ReadAll(io.LimitReader(f, MaxOverrideBytes+1))
	if err != nil || len(data) > MaxOverrideBytes {
		return nil, false
	}

	return data, true
}
