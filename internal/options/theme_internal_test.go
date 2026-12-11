package options

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWithTheme_AcceptsThePresets(t *testing.T) {
	cases := []struct {
		in   string
		want Theme
	}{
		{"", ThemeGopherPass},
		{"gopherpass", ThemeGopherPass},
		{"lufox", ThemeLufox},
		{" LuFox ", ThemeLufox},
		{"\tGOPHERPASS", ThemeGopherPass},
	}
	for _, c := range cases {
		b, err := DefaultBranding().WithTheme(c.in)
		require.NoError(t, err, "theme %q", c.in)
		assert.Equal(t, c.want, b.Theme, "theme %q", c.in)
	}
}

func TestTheme_StringIsTheSettingValue(t *testing.T) {
	assert.Equal(t, "gopherpass", ThemeGopherPass.String())
	assert.Equal(t, "lufox", ThemeLufox.String())
	assert.Equal(t, "Theme(9)", Theme(9).String())
}

func TestWithTheme_RejectsUnknownValues(t *testing.T) {
	for _, in := range []string{"lufox-dark", "netresearch", "default", "1"} {
		_, err := DefaultBranding().WithTheme(in)
		require.Error(t, err, "theme %q", in)
		assert.True(t, errors.Is(err, ErrUnknownTheme), "theme %q: %v", in, err)
		assert.Contains(t, err.Error(), in)
	}
}

// The error quotes the value as the operator wrote it, not the normalised
// form the lookup uses, so it can be found in the configuration.
func TestWithTheme_QuotesTheValueAsGiven(t *testing.T) {
	_, err := DefaultBranding().WithTheme(" Purple ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), `" Purple "`)
}

func TestBuildBranding_ReportsAnUnknownThemeAsConfigError(t *testing.T) {
	errs := &ConfigError{}
	buildBranding("", DefaultProductName, "", "", true, "purple", errs)
	require.True(t, errs.HasErrors())
	assert.Contains(t, errs.Error(), "BRANDING_THEME")
}

// A Branding that never went through NewBranding falls back to the default;
// one that did is kept, even with an empty product name.
func TestBranding_OrDefault(t *testing.T) {
	assert.Equal(t, DefaultBranding(), Branding{}.OrDefault())
	assert.Equal(t, DefaultBranding(), Branding{ProductName: "Acme"}.OrDefault())

	logoOnly, err := NewBranding("", "", "", "Acme Corporation", true)
	require.NoError(t, err)
	assert.Equal(t, logoOnly, logoOnly.OrDefault())
}

func TestDefaultBranding_IsTheGopherPassPreset(t *testing.T) {
	b := DefaultBranding()
	assert.Equal(t, ThemeGopherPass, b.Theme)
	assert.False(t, b.IsLufox())
	assert.True(t, b.ShowsCompanion())
	assert.Equal(t, "#b8e9f4", b.ThemeColor())
}

func TestLufox_ShowsItsLogoWithAnAltText(t *testing.T) {
	b, err := DefaultBranding().WithTheme("lufox")
	require.NoError(t, err)

	assert.True(t, b.ShowsLufoxLogo())
	assert.False(t, b.ShowsCompanion(), "the keyholder belongs to the stock look")
	assert.Equal(t, "Lufox", b.LogoAltText(), "the logo names the company, not the product beside it")
	assert.Equal(t, "#F5F3EE", b.ThemeColor())
}

// Without a product name the operator's name is the logo alt text, but the
// Lufox logo names Lufox. The name then becomes the wordmark, so it stays in
// the header, and the operator's logo next to it is decorative.
func TestLufox_KeepsTheOperatorNameWithoutAWordmark(t *testing.T) {
	errs := &ConfigError{}
	b := buildBranding("", "", "", "Acme Corporation", true, "lufox", errs)
	require.False(t, errs.HasErrors(), "%v", errs)

	assert.True(t, b.ShowsLufoxLogo())
	assert.Equal(t, "Acme Corporation", b.Wordmark())
	assert.Equal(t, "Lufox", b.LogoAltText())
	assert.Empty(t, b.OperatorLogoAltText(), "a logo beside the wordmark is decorative")

	// The stock look shows no wordmark here; the logo carries the name.
	stock := buildBranding("", "", "", "Acme Corporation", true, "", errs)
	require.False(t, errs.HasErrors(), "%v", errs)
	assert.Empty(t, stock.Wordmark())
	assert.Equal(t, "Acme Corporation", stock.LogoAltText())
}

// An operator's own logo wins over the preset's; a branding directory with
// only a favicon does not replace the logo.
func TestLufox_OperatorLogoWins(t *testing.T) {
	favicon := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(favicon, "favicon.ico"), []byte("ico"), 0o600))
	logo := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(logo, "logo.webp"), []byte("webp"), 0o600))

	for dir, wantLufoxLogo := range map[string]bool{favicon: true, logo: false} {
		errs := &ConfigError{}
		b := buildBranding(dir, DefaultProductName, "", "", true, "lufox", errs)
		require.False(t, errs.HasErrors(), "%v", errs)
		assert.Equal(t, wantLufoxLogo, b.ShowsLufoxLogo(), "Lufox logo shown for %s", dir)
		assert.Equal(t, !wantLufoxLogo, b.HasLogo)
	}
}

func TestBranding_ThemeColor(t *testing.T) {
	tests := []struct {
		theme Theme
		want  string
	}{
		{ThemeGopherPass, "#b8e9f4"},
		{ThemeLufox, "#F5F3EE"},
		// A theme without a color of its own keeps the stock browser chrome.
		{Theme(99), "#b8e9f4"},
	}
	for _, tt := range tests {
		if got := (Branding{Theme: tt.theme}).ThemeColor(); got != tt.want {
			t.Errorf("ThemeColor() for theme %d = %q, want %q", tt.theme, got, tt.want)
		}
	}
}
