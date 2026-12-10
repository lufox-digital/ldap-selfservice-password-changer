package static_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/web/static"
)

func TestManifest_CarriesTheNameAndColor(t *testing.T) {
	data, err := static.Manifest("Acme Passwords", "#F5F3EE")
	if err != nil {
		t.Fatalf("Manifest: %v", err)
	}

	var got struct {
		Name            string `json:"name"`
		ShortName       string `json:"short_name"`
		ThemeColor      string `json:"theme_color"`
		BackgroundColor string `json:"background_color"`
		Display         string `json:"display"`
		Icons           []struct {
			Src   string `json:"src"`
			Sizes string `json:"sizes"`
			Type  string `json:"type"`
		} `json:"icons"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("manifest is not JSON: %v", err)
	}

	if got.Name != "Acme Passwords" || got.ShortName != "Acme Passwords" {
		t.Errorf("name = %q, short_name = %q, want both %q", got.Name, got.ShortName, "Acme Passwords")
	}
	if got.ThemeColor != "#F5F3EE" || got.BackgroundColor != "#F5F3EE" {
		t.Errorf("theme_color = %q, background_color = %q, want both #F5F3EE", got.ThemeColor, got.BackgroundColor)
	}
	if got.Display != "standalone" {
		t.Errorf("display = %q, want standalone", got.Display)
	}

	// The icons must be files a branding directory can replace, so the
	// installed app follows the operator's icons.
	if len(got.Icons) != 2 {
		t.Fatalf("got %d icons, want 2", len(got.Icons))
	}
	for _, icon := range got.Icons {
		name := filepath.Base(icon.Src)
		if icon.Src != "/static/"+name || icon.Type != "image/png" {
			t.Errorf("icon %+v is not a PNG below /static/", icon)
		}
		if !static.Supplies(writeAsset(t, name), name) {
			t.Errorf("icon %s is not a file a branding directory can replace", name)
		}
	}
}

// writeAsset returns a fresh branding directory holding name.
func writeAsset(t *testing.T, name string) string {
	t.Helper()

	dir := t.TempDir()
	writeFile(t, dir, name, "asset")

	return dir
}

func TestReadOverride(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, static.ManifestFile, `{"name":"Operator"}`)
	writeFile(t, dir, "notes.txt", "not an asset")

	withManifest := newOverlay(t, dir)
	withoutManifest := newOverlay(t, t.TempDir())

	if got, ok := static.ReadOverride(withManifest, static.ManifestFile); !ok || string(got) != `{"name":"Operator"}` {
		t.Errorf("an overlay holding site.webmanifest should return its content, got %q, %v", got, ok)
	}
	if _, ok := static.ReadOverride(withoutManifest, static.ManifestFile); ok {
		t.Error("an overlay without site.webmanifest has no override; the manifest is generated, not built in")
	}
	if _, ok := static.ReadOverride(withManifest, "notes.txt"); ok {
		t.Error("a file outside the allowlist must not count as an override")
	}
	if _, ok := static.ReadOverride(fstest.MapFS{static.ManifestFile: {Data: []byte("{}")}}, static.ManifestFile); ok {
		t.Error("a file system that is not an overlay has no overrides")
	}

	oversized := t.TempDir()
	writeFile(t, oversized, static.ManifestFile, strings.Repeat("x", static.MaxOverrideBytes+1))
	if _, ok := static.ReadOverride(newOverlay(t, oversized), static.ManifestFile); ok {
		t.Error("an override above the size cap must not be read")
	}
}

func TestSupplies(t *testing.T) {
	valid := t.TempDir()
	writeFile(t, valid, static.LightLogo, "logo")
	writeFile(t, valid, "notes.txt", "not an asset")

	escaping := t.TempDir()
	outside := filepath.Join(t.TempDir(), "elsewhere.webp")
	if err := os.WriteFile(outside, []byte("logo"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(escaping, static.LightLogo)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	tests := []struct {
		name string
		dir  string
		file string
		want bool
	}{
		{"servable logo", valid, static.LightLogo, true},
		{"no branding directory", "", static.LightLogo, false},
		{"file not in the directory", valid, static.DarkLogo, false},
		{"name outside the allowlist", valid, "notes.txt", false},
		{"directory that does not exist", filepath.Join(valid, "missing"), static.LightLogo, false},
		{"symlink leaving the directory", escaping, static.LightLogo, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := static.Supplies(tt.dir, tt.file); got != tt.want {
				t.Errorf("Supplies(%q, %q) = %v, want %v", tt.dir, tt.file, got, tt.want)
			}
		})
	}
}
