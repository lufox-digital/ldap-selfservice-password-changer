//nolint:testpackage // exercises the same template renderers as branding_test.go
package templates

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
	"github.com/netresearch/ldap-selfservice-password-changer/internal/web/static"
)

func TestKeyholderProgressiveEnhancement(t *testing.T) {
	opts := &options.Opts{Branding: options.DefaultBranding()}
	page, err := RenderIndex(opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{
		`character="keyholder"`, `src="/static/logo.webp"`,
		`src="` + static.AssetPath("companion/keyholder-login.js") + `"`, `autocomplete="current-password"`,
	} {
		if !strings.Contains(string(page), required) {
			t.Errorf("missing login enhancement or fallback: %s", required)
		}
	}
	for _, asset := range []string{
		"avatar.css", "keyholder-login.js", "login-companion.js", "gopher-rigs.js", "animation-random.js",
		"vendor/three.module.js", "vendor/three.core.js",
	} {
		if data, readErr := static.Static.ReadFile("companion/" + asset); readErr != nil || len(data) == 0 {
			t.Errorf("companion asset %s is not embedded: %v", asset, readErr)
		}
	}
}

func TestKeyholderPreservesOperatorBranding(t *testing.T) {
	brand, err := options.NewBranding(t.TempDir(), "Acme", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	page, err := RenderIndex(&options.Opts{Branding: brand})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), "login-companion") || !strings.Contains(string(page), `src="/static/logo.webp"`) {
		t.Fatal("operator branding must keep its logo without loading the companion")
	}
}

// The companion's own minimum height must not override the header sizes that
// tailwind.css sets, or the start page's header is taller than the static logo
// on the other pages; it must still keep the button a 44px touch target.
func TestKeyholderMinimumHeightLetsTheHeaderSizesApply(t *testing.T) {
	avatar, err := static.Static.ReadFile("companion/avatar.css")
	if err != nil {
		t.Fatal(err)
	}
	host := regexp.MustCompile(`(?s)\n:host \{([^}]*)\}`).FindSubmatch(avatar)
	if host == nil {
		t.Fatal("avatar.css has no :host rule")
	}
	floor := regexp.MustCompile(`min-height: (\d+)px;`).FindSubmatch(host[1])
	if floor == nil {
		t.Fatal("avatar.css :host has no min-height in px")
	}
	minHeight, err := strconv.Atoi(string(floor[1]))
	if err != nil {
		t.Fatal(err)
	}
	if minHeight < 44 {
		t.Errorf("min-height %dpx makes the keyholder button smaller than 44px", minHeight)
	}
	css, err := os.ReadFile("../tailwind.css")
	if err != nil {
		t.Fatal(err)
	}
	heights := regexp.MustCompile(`--companion-height: (\d+(?:\.\d+)?)rem;`).FindAllSubmatch(css, -1)
	if len(heights) == 0 {
		t.Fatal("tailwind.css sets no --companion-height")
	}
	for _, h := range heights {
		rem, err := strconv.ParseFloat(string(h[1]), 64)
		if err != nil {
			t.Fatal(err)
		}
		if px := rem * 16; float64(minHeight) > px {
			t.Errorf("min-height %dpx overrides --companion-height %srem (%gpx)", minHeight, h[1], px)
		}
	}
}
