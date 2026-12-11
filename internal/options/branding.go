package options

import (
	"errors"
	"fmt"
	"strings"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/web/static"
)

// DefaultProductName is the wordmark shown when BRANDING_PRODUCT_NAME is unset.
const DefaultProductName = "GopherPass"

// defaultPageTitleSuffix is appended to the product name when no explicit page
// title is configured.
const defaultPageTitleSuffix = " — Self-service password change & reset"

// Theme is a visual preset selectable with BRANDING_THEME.
type Theme uint8

// Theme presets. The zero value is the stock look.
const (
	// ThemeGopherPass is the stock look: Tailwind colors, system fonts and
	// the gopher.
	ThemeGopherPass Theme = iota
	// ThemeLufox applies the Lufox Digital colors, fonts, logo and legal
	// footer.
	ThemeLufox
)

// themeNames maps the BRANDING_THEME values to the presets.
var themeNames = map[string]Theme{
	"gopherpass": ThemeGopherPass,
	"lufox":      ThemeLufox,
}

// String returns the BRANDING_THEME value that selects t.
func (t Theme) String() string {
	for name, theme := range themeNames {
		if theme == t {
			return name
		}
	}

	return fmt.Sprintf("Theme(%d)", uint8(t))
}

// lufoxLogoAlt names what the Lufox logo shows. It is a different name from
// the product wordmark beside it, so unlike a product logo it is not
// decorative.
const lufoxLogoAlt = "Lufox"

// themeColors maps each preset to the color of the browser chrome in light
// mode.
var themeColors = map[Theme]string{
	ThemeGopherPass: "#b8e9f4",
	ThemeLufox:      "#F5F3EE",
}

// ErrUnknownTheme is returned for a BRANDING_THEME value that names no preset.
var ErrUnknownTheme = errors.New("unknown theme; valid values are gopherpass and lufox")

// ErrNoBrandName is returned when neither a wordmark nor logo alt text is
// configured, leaving the page header with nothing but a decorative image.
var ErrNoBrandName = errors.New(
	"BRANDING_PRODUCT_NAME is empty, so the logo is the only branding left: " +
		"set BRANDING_LOGO_ALT to the name it depicts, otherwise the header conveys the brand " +
		"to sighted users only",
)

// Branding holds the customisable presentation of the web UI. Build it with
// NewBranding — the derived fields and the accessibility guarantees do not
// hold for a hand-assembled value.
type Branding struct {
	// Dir is the operator-supplied directory layered over the embedded static
	// assets. Empty means no overrides.
	Dir string

	// ProductName is the wordmark rendered next to the logo. Empty renders no
	// wordmark, which is only permitted alongside a non-empty LogoAlt.
	ProductName string

	// PageTitle is the browser tab title of the start page. The reset pages
	// keep their own prefix and append Name instead.
	PageTitle string

	// LogoAlt describes the logo for deployments that show no wordmark. It is
	// deliberately ignored while a wordmark is rendered — see LogoAltText.
	LogoAlt string

	// ShowAttribution controls the "Built by Lufox" footer line.
	ShowAttribution bool

	// HasDarkLogo reports whether the branding directory supplies a dark-mode
	// logo variant.
	HasDarkLogo bool

	// HasLogo reports whether the branding directory supplies logo.webp. An
	// operator's own logo wins over the logo of a theme preset.
	HasLogo bool

	// Theme is the visual preset. Set it with WithTheme; the zero value is
	// ThemeGopherPass.
	Theme Theme
}

// NewBranding derives and validates a branding configuration.
//
// The only rejected combination is an empty wordmark with no logo alt text:
// the header would then consist of a decorative image alone, so the brand
// would reach sighted users only. Everything else has a sensible default.
func NewBranding(dir, productName, pageTitle, logoAlt string, showAttribution bool) (Branding, error) {
	b := Branding{
		Dir:             dir,
		ProductName:     productName,
		PageTitle:       pageTitle,
		LogoAlt:         logoAlt,
		ShowAttribution: showAttribution,
	}

	if productName == "" && logoAlt == "" {
		return b, ErrNoBrandName
	}

	if b.PageTitle == "" {
		b.PageTitle = b.Name() + defaultPageTitleSuffix
	}

	hasDarkLogo, err := static.ValidateOverlay(dir)
	if err != nil {
		return b, fmt.Errorf("branding directory: %w", err)
	}
	b.HasDarkLogo = hasDarkLogo
	b.HasLogo = static.Supplies(dir, static.LightLogo)

	return b, nil
}

// WithTheme returns b with the named preset. An empty name selects the stock
// look. The other BRANDING_* settings keep their meaning under every preset:
// the wordmark, the page title and BRANDING_DIR assets are the operator's.
func (b Branding) WithTheme(theme string) (Branding, error) {
	name := strings.ToLower(strings.TrimSpace(theme))
	if name == "" {
		b.Theme = ThemeGopherPass

		return b, nil
	}
	t, ok := themeNames[name]
	if !ok {
		return b, fmt.Errorf("%w: %q", ErrUnknownTheme, theme)
	}
	b.Theme = t

	return b, nil
}

// IsLufox reports whether the Lufox preset is active.
func (b Branding) IsLufox() bool {
	return b.Theme == ThemeLufox
}

// ShowsLufoxLogo reports whether the header shows the Lufox logo: the preset
// is active and the operator supplies no logo of their own.
func (b Branding) ShowsLufoxLogo() bool {
	return b.IsLufox() && !b.HasLogo
}

// ShowsCompanion reports whether the start page shows the animated keyholder.
// It belongs to the stock look only: any branding directory or a preset
// replaces it with a static logo.
func (b Branding) ShowsCompanion() bool {
	return b.Dir == "" && !b.HasDarkLogo && !b.IsLufox()
}

// DefaultBranding is the configuration a deployment that sets nothing ends up
// with. Tests that assemble an Opts by hand should start from this rather than
// from a zero Branding, which would render an empty title.
func DefaultBranding() Branding {
	b, err := NewBranding("", DefaultProductName, "", "", true)
	if err != nil {
		panic("default branding must be valid: " + err.Error())
	}

	return b
}

// OrDefault returns b, or DefaultBranding when b never went through
// NewBranding. An Opts assembled by hand rather than by ParseArgs carries such
// a Branding, which would render an empty title and an unnamed logo and
// manifest. NewBranding always derives a non-empty PageTitle, so an empty one
// is a reliable marker. The pages and the manifest both use this rule, so they
// cannot disagree about which branding applies.
func (b Branding) OrDefault() Branding {
	if b.PageTitle == "" {
		return DefaultBranding()
	}

	return b
}

// Name returns the deployment's display name: the wordmark when one is shown,
// otherwise the logo's alternative text. NewBranding guarantees at least one
// of the two is set, so the result is never empty and sub-page titles never
// degrade to a dangling separator.
func (b Branding) Name() string {
	if b.ProductName != "" {
		return b.ProductName
	}

	return b.LogoAlt
}

// Wordmark returns the text shown beside the logo: the product name. Under
// the Lufox preset without a product name it is LogoAlt instead, because the
// Lufox logo names the company behind the preset, so the operator's name would
// otherwise appear nowhere in the header.
func (b Branding) Wordmark() string {
	if b.ProductName == "" && b.ShowsLufoxLogo() {
		return b.LogoAlt
	}

	return b.ProductName
}

// LogoAltText returns the alt attribute for the header logo: "Lufox" for the
// preset's logo, otherwise that of the operator's logo (OperatorLogoAltText).
func (b Branding) LogoAltText() string {
	if b.ShowsLufoxLogo() {
		return lufoxLogoAlt
	}

	return b.OperatorLogoAltText()
}

// OperatorLogoAltText returns the alt attribute for a logo the operator
// supplies, or the stock one.
//
// The logo is decorative whenever the wordmark is rendered: the wordmark
// already carries the name, and repeating it in alt text makes a screen reader
// announce the brand twice. LogoAlt therefore takes effect only when no
// wordmark is shown — configuring both is accepted, and the alt text is the
// part that yields.
func (b Branding) OperatorLogoAltText() string {
	if b.Wordmark() != "" {
		return ""
	}

	return b.LogoAlt
}

// ThemeColor returns the color of the browser chrome and of the installed
// app's splash screen.
func (b Branding) ThemeColor() string {
	if color, ok := themeColors[b.Theme]; ok {
		return color
	}

	return themeColors[ThemeGopherPass]
}

// buildBranding adapts NewBranding to the collecting error style used while
// parsing options, so a bad value joins the other configuration errors
// instead of aborting on the first one.
func buildBranding(
	dir, productName, pageTitle, logoAlt string, showAttribution bool, theme string, errs *ConfigError,
) Branding {
	b, err := NewBranding(dir, productName, pageTitle, logoAlt, showAttribution)
	if err != nil {
		if errors.Is(err, ErrNoBrandName) {
			errs.Add(err.Error())
		} else {
			errs.Add(fmt.Sprintf("invalid value for BRANDING_DIR: %v", err))
		}
	}

	b, err = b.WithTheme(theme)
	if err != nil {
		errs.Add(fmt.Sprintf("invalid value for BRANDING_THEME: %v", err))
	}

	return b
}
