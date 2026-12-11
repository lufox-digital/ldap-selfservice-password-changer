//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

func lufoxBranding(t *testing.T, showAttribution bool) options.Branding {
	t.Helper()
	b, err := options.NewBranding("", options.DefaultProductName, "", "", showAttribution)
	if err != nil {
		t.Fatal(err)
	}
	b, err = b.WithTheme("lufox")
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// The default look requests no web fonts and carries no preset marker.
func TestTheme_DefaultLoadsNoPresetAssets(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		for _, unwanted := range []string{"data-brand", "fonts/", "lufox/logo", "lufox-footer", "Impressum"} {
			if strings.Contains(html, unwanted) {
				t.Errorf("%s: default theme renders %q", name, unwanted)
			}
		}
	}
}

func TestTheme_LufoxMarksThePageAndPreloadsItsFonts(t *testing.T) {
	for name, html := range renderAllPages(t, lufoxBranding(t, true)) {
		if !strings.Contains(html, `<html lang="en" class="page-html" data-brand="lufox">`) {
			t.Errorf("%s: html element lacks data-brand=\"lufox\"", name)
		}
		for _, font := range []string{"manrope-latin-wght-normal.woff2", "ibm-plex-sans-latin-wght-normal.woff2"} {
			preload := regexp.MustCompile(`<link rel="preload" href="[^"]*fonts/` + regexp.QuoteMeta(font) +
				`" as="font" type="font/woff2" crossorigin`)
			if !preload.MatchString(html) {
				t.Errorf("%s: no preload for %s", name, font)
			}
		}
		// One tag that theme-init.ts switches with the dark class: the page
		// theme can differ from the system preference a media query follows.
		metas := regexp.MustCompile(`<meta name="theme-color"[^>]*>`).FindAllString(html, -1)
		if len(metas) != 1 {
			t.Fatalf("%s: want one theme-color tag, got %v", name, metas)
		}
		if strings.Contains(metas[0], "media=") {
			t.Errorf("%s: theme-color follows the system preference, not the page theme: %s", name, metas[0])
		}
		if !strings.Contains(metas[0], `content="#F5F3EE" data-light="#F5F3EE" data-dark="#15171C"`) {
			t.Errorf("%s: theme-color does not carry the preset's light and dark values: %s", name, metas[0])
		}
	}
}

func TestTheme_LufoxShowsItsLogoInsteadOfTheKeyholder(t *testing.T) {
	for name, html := range renderAllPages(t, lufoxBranding(t, true)) {
		if strings.Contains(html, "<login-companion") {
			t.Errorf("%s: the keyholder belongs to the default look", name)
		}
		for _, logo := range []string{"lufox/logo.svg", "lufox/logo-dark.svg"} {
			img := regexp.MustCompile(`<img src="[^"]*` + regexp.QuoteMeta(logo) + `"[^>]*alt="Lufox"`)
			if !img.MatchString(html) {
				t.Errorf("%s: header lacks %s with alt=\"Lufox\"", name, logo)
			}
		}
	}
}

// An operator's logo.webp replaces the Lufox logo in the header; the footer
// keeps the Lufox logo, which belongs to the legal block.
func TestTheme_LufoxYieldsTheHeaderToTheOperatorLogo(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "logo.webp"), []byte("webp"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := options.NewBranding(dir, options.DefaultProductName, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if b, err = b.WithTheme("lufox"); err != nil {
		t.Fatal(err)
	}
	header := regexp.MustCompile(`(?s)<header.*?</header>`)
	for name, html := range renderAllPages(t, b) {
		h := header.FindString(html)
		if strings.Contains(h, "lufox/logo") {
			t.Errorf("%s: header shows the Lufox logo although BRANDING_DIR supplies logo.webp", name)
		}
		if !strings.Contains(h, "/static/logo.webp") {
			t.Errorf("%s: header does not show the operator logo: %s", name, h)
		}
	}
}

// The legal links stay when the source-code link is switched off, and every
// footer link is a touch target of at least 44 by 44 pixels (WCAG 2.5.5).
func TestTheme_LufoxFooterKeepsTheLegalLinks(t *testing.T) {
	anchor := regexp.MustCompile(`<a href="([^"]*)"[^>]*\bclass="([^"]*)"[^>]*>([^<]*)</a>`)
	for _, attribution := range []bool{true, false} {
		for name, html := range renderAllPages(t, lufoxBranding(t, attribution)) {
			for _, link := range []string{
				`<a href="https://www.lufox.de/impressum/" lang="de" `,
				`<a href="https://www.lufox.de/datenschutz/" lang="de" `,
				">Impressum</a>", ">Datenschutz</a>", "Lufox Digital GmbH",
			} {
				if !strings.Contains(html, link) {
					t.Errorf("%s (attribution %v): footer lacks %s", name, attribution, link)
				}
			}
			if got := strings.Contains(html, "GopherPass on GitHub"); got != attribution {
				t.Errorf("%s (attribution %v): source link shown = %v", name, attribution, got)
			}
			checkFooterTouchTargets(t, name, anchor, html)
		}
	}
}

func checkFooterTouchTargets(t *testing.T, name string, anchor *regexp.Regexp, html string) {
	t.Helper()
	footer := regexp.MustCompile(`(?s)<footer[^>]*lufox-footer.*?</footer>`).FindString(html)
	links := anchor.FindAllStringSubmatch(footer, -1)
	if len(links) < 2 || len(links) != strings.Count(footer, "<a ") {
		t.Fatalf("%s: footer links without a class: %s", name, footer)
	}
	for _, link := range links {
		classes := " " + link[2] + " "
		for _, want := range []string{"inline-flex", "items-center", "min-h-11", "min-w-11"} {
			if !strings.Contains(classes, " "+want+" ") {
				t.Errorf("%s: footer link %q lacks %s", name, link[3], want)
			}
		}
	}
}

// Every gray-N and blue-N step the pages use must have a Lufox value, or the
// preset leaves a stock Tailwind color on screen. The ramps are mapped whole
// in tailwind.css; this catches a template or script that starts using a
// step the preset does not map.
func TestTheme_LufoxMapsEveryColorStepInUse(t *testing.T) {
	used := map[string]bool{}
	step := regexp.MustCompile(`\b(?:text|bg|border|ring|ring-offset|outline|divide|fill|stroke` +
		`|placeholder|decoration|accent|caret)-((?:gray|blue)-\d+)\b`)
	var files []string
	for _, pattern := range []string{"*.html", "*/*.html", "../static/js/*.ts"} {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	if len(files) < 10 {
		t.Fatalf("found only %d template and script files: %v", len(files), files)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range step.FindAllStringSubmatch(string(data), -1) {
			used[m[1]] = true
		}
	}
	if !used["gray-900"] || !used["blue-800"] {
		t.Fatalf("color step scan found no gray-900 or blue-800, so it is broken: %v", used)
	}

	css, err := os.ReadFile("../tailwind.css")
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?s)\nhtml\[data-brand="lufox"\] \{(.*?)\n\}`).FindSubmatch(css)
	if block == nil {
		t.Fatal("tailwind.css has no html[data-brand=\"lufox\"] block")
	}

	var missing []string
	for s := range used {
		if !strings.Contains(string(block[1]), "--color-"+s+":") {
			missing = append(missing, s)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("the Lufox preset maps no value for %v", missing)
	}
}

// The primary button changes color on hover in both color schemes: the step
// its hover class names must have a different Lufox value from its base step.
func TestTheme_LufoxPrimaryButtonHoverChangesColor(t *testing.T) {
	css, err := os.ReadFile("../tailwind.css")
	if err != nil {
		t.Fatal(err)
	}
	light := lufoxBlueRamp(t, css, `html[data-brand="lufox"]`)
	dark := map[string]string{}
	for k, v := range light {
		dark[k] = v
	}
	for k, v := range lufoxBlueRamp(t, css, `html.dark[data-brand="lufox"]`) {
		dark[k] = v
	}

	steps := primaryButtonBlueSteps(t)
	for _, scheme := range []struct {
		name, base, hover string
		values            map[string]string
	}{
		{"light", "bg-", "hover:bg-", light},
		{"dark", "dark:bg-", "dark:hover:bg-", dark},
	} {
		base, hover := steps[scheme.base], steps[scheme.hover]
		if base == "" || hover == "" {
			t.Fatalf("%s: primary button lacks a blue %s or %s class: %v", scheme.name, scheme.base, scheme.hover, steps)
		}
		if scheme.values[base] == "" || scheme.values[hover] == "" {
			t.Fatalf("%s: the preset maps no value for %s or %s", scheme.name, base, hover)
		}
		if scheme.values[base] == scheme.values[hover] {
			t.Errorf("%s: %s and %s are both %s, so hover shows no change", scheme.name, base, hover, scheme.values[base])
		}
	}
}

// Under a contrast preference the card must stay distinct from the background
// of hovered buttons on it, or hover gives no feedback. In light mode the card
// is white and hover is gray-100; in dark mode the card is gray-900 and hover
// (and the inputs) gray-800.
func TestTheme_LufoxContrastPreferenceKeepsHoverVisible(t *testing.T) {
	css, err := os.ReadFile("../tailwind.css")
	if err != nil {
		t.Fatal(err)
	}
	const light, dark = `html[data-brand="lufox"]`, `html.dark[data-brand="lufox"]`
	for _, contrast := range []string{"less", "more"} {
		media := lufoxContrastBlock(t, css, contrast)
		lightGray100 := lufoxGrayValue(t, css, media, light, "gray-100")
		if lightGray100 == "#ffffff" {
			t.Errorf("light %s-contrast gray-100 is white like the card, so hover shows no change", contrast)
		}
		card, hover := lufoxGrayValue(t, css, media, dark, "gray-900"), lufoxGrayValue(t, css, media, dark, "gray-800")
		if card == hover {
			t.Errorf("dark %s-contrast gray-900 is %s, the same as gray-800, so hover shows no change", contrast, card)
		}
	}
}

// The preset's card has no border, so the dark footer at its bottom reaches
// its edges; a transparent border would leave a strip of page color around it.
func TestTheme_LufoxCardHasNoBorder(t *testing.T) {
	css, err := os.ReadFile("../tailwind.css")
	if err != nil {
		t.Fatal(err)
	}
	card := regexp.MustCompile(`(?s)\nhtml\[data-brand="lufox"\] \.page-card \{(.*?)\n\}`).FindSubmatch(css)
	if card == nil {
		t.Fatal("tailwind.css has no html[data-brand=\"lufox\"] .page-card rule")
	}
	if !regexp.MustCompile(`border-width: 0;`).Match(card[1]) {
		t.Errorf("the Lufox card keeps a border: %s", card[1])
	}
}

// lufoxContrastBlock returns the body of the prefers-contrast media block
// that holds the Lufox rules.
func lufoxContrastBlock(t *testing.T, css []byte, contrast string) string {
	t.Helper()
	pattern := regexp.MustCompile(`(?s)\n@media \(prefers-contrast: ` + contrast + `\) \{(.*?)\n\}`)
	for _, m := range pattern.FindAllSubmatch(css, -1) {
		if strings.Contains(string(m[1]), `data-brand="lufox"`) {
			return string(m[1])
		}
	}
	t.Fatalf("tailwind.css has no prefers-contrast: %s block for the Lufox preset", contrast)

	return ""
}

// lufoxGrayValue returns the value of a gray step for selector (the light or
// the dark preset) under a contrast media block: the preset's ramp for that
// scheme, overridden by the last media rule whose selector list names
// selector. A light-only media rule is ignored in dark mode, because the dark
// ramp outranks it for every gray step it sets.
func lufoxGrayValue(t *testing.T, css []byte, media, selector, step string) string {
	t.Helper()
	value := regexp.MustCompile(`--color-` + step + `: (#[0-9a-f]+);`)
	var got string
	blocks := []string{`html[data-brand="lufox"]`}
	if strings.HasPrefix(selector, "html.dark") {
		blocks = append(blocks, selector)
	}
	for _, block := range blocks {
		body := regexp.MustCompile(`(?s)\n` + regexp.QuoteMeta(block) + ` \{(.*?)\n\}`).FindSubmatch(css)
		if body == nil {
			t.Fatalf("tailwind.css has no %s block", block)
		}
		if v := value.FindSubmatch(body[1]); v != nil {
			got = string(v[1])
		}
	}
	comment := regexp.MustCompile(`(?s)/\*.*?\*/`)
	for _, rule := range regexp.MustCompile(`(?s)([^{}]*)\{([^{}]*)\}`).FindAllStringSubmatch(media, -1) {
		names := false
		for _, s := range strings.Split(comment.ReplaceAllString(rule[1], ""), ",") {
			names = names || strings.TrimSpace(s) == selector
		}
		if v := value.FindStringSubmatch(rule[2]); names && v != nil {
			got = v[1]
		}
	}
	if got == "" {
		t.Fatalf("no %s value for %s", step, selector)
	}

	return got
}

// lufoxBlueRamp returns the blue-N values that the tailwind.css block for
// selector sets.
func lufoxBlueRamp(t *testing.T, css []byte, selector string) map[string]string {
	t.Helper()
	block := regexp.MustCompile(`(?s)\n` + regexp.QuoteMeta(selector) + ` \{(.*?)\n\}`).FindSubmatch(css)
	if block == nil {
		t.Fatalf("tailwind.css has no %s block", selector)
	}
	values := map[string]string{}
	for _, m := range regexp.MustCompile(`--color-(blue-\d+): (#[0-9a-f]+);`).FindAllSubmatch(block[1], -1) {
		values[string(m[1])] = string(m[2])
	}

	return values
}

// primaryButtonBlueSteps returns the blue step of each background class of
// the primary button, keyed by its variant prefix ("bg-", "hover:bg-", ...).
func primaryButtonBlueSteps(t *testing.T) map[string]string {
	t.Helper()
	class := regexp.MustCompile(`class="([^"]*)"`).FindStringSubmatch(rawButtonPrimary)
	if class == nil {
		t.Fatal("button-primary.html has no class attribute")
	}
	steps := map[string]string{}
	for _, token := range strings.Fields(class[1]) {
		for _, prefix := range []string{"bg-", "hover:bg-", "dark:bg-", "dark:hover:bg-"} {
			if strings.HasPrefix(token, prefix+"blue-") {
				steps[prefix] = strings.TrimPrefix(token, prefix)
			}
		}
	}

	return steps
}

// A logo-dark.webp alone replaces only the dark Lufox file, as it replaces
// only the stock dark logo in the default look.
func TestTheme_LufoxHonoursTheOperatorDarkLogo(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "logo-dark.webp"), []byte("webp"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := options.NewBranding(dir, options.DefaultProductName, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if b, err = b.WithTheme("lufox"); err != nil {
		t.Fatal(err)
	}
	header := regexp.MustCompile(`(?s)<header.*?</header>`)
	for name, html := range renderAllPages(t, b) {
		h := header.FindString(html)
		if !strings.Contains(h, "lufox/logo.svg") {
			t.Errorf("%s: header lost the light Lufox logo: %s", name, h)
		}
		if strings.Contains(h, "lufox/logo-dark.svg") {
			t.Errorf("%s: header shows the Lufox dark logo although BRANDING_DIR supplies logo-dark.webp", name)
		}
		checkOperatorDarkLogoBox(t, name, h)
	}
}

// Without a product name the operator's name is BRANDING_LOGO_ALT. The Lufox
// logo carries "Lufox", so the name becomes the wordmark instead of vanishing
// from the header, while title and manifest already use it.
func TestTheme_LufoxKeepsTheOperatorNameInTheHeader(t *testing.T) {
	b, err := options.NewBranding("", "", "", "Acme Corporation", true)
	if err != nil {
		t.Fatal(err)
	}
	if b, err = b.WithTheme("lufox"); err != nil {
		t.Fatal(err)
	}
	header := regexp.MustCompile(`(?s)<header.*?</header>`)
	for name, html := range renderAllPages(t, b) {
		h := header.FindString(html)
		if !regexp.MustCompile(`<p [^>]*>Acme Corporation</p>`).MatchString(h) {
			t.Errorf("%s: header does not name the operator: %s", name, h)
		}
	}
}

// The operator's dark logo gets the alt text it gets in the default look:
// empty beside a wordmark, LogoAlt otherwise — never the Lufox logo's "Lufox".
func TestTheme_LufoxOperatorDarkLogoKeepsItsAltText(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "logo-dark.webp"), []byte("webp"), 0o600); err != nil {
		t.Fatal(err)
	}
	darkImg := regexp.MustCompile(`(?s)<img\s+src="/static/logo-dark\.webp"[^>]*>`)
	for _, tc := range []struct{ product, logoAlt string }{
		{options.DefaultProductName, ""},
		{options.DefaultProductName, "Acme Corporation"},
		{"", "Acme Corporation"},
	} {
		b, err := options.NewBranding(dir, tc.product, "", tc.logoAlt, true)
		if err != nil {
			t.Fatal(err)
		}
		if b, err = b.WithTheme("lufox"); err != nil {
			t.Fatal(err)
		}
		for name, html := range renderAllPages(t, b) {
			img := darkImg.FindString(html)
			if img == "" {
				t.Fatalf("%s (%+v): no operator dark logo rendered", name, tc)
			}
			if !strings.Contains(img, `alt=""`) {
				t.Errorf("%s (%+v): operator dark logo beside a wordmark should be decorative: %s", name, tc, img)
			}
		}
	}
}

// checkOperatorDarkLogoBox checks that the operator's dark logo in header h
// has the Lufox logo's box, so the header keeps its height in both schemes.
func checkOperatorDarkLogoBox(t *testing.T, page, h string) {
	t.Helper()
	img := regexp.MustCompile(`<img\s+src="/static/logo-dark\.webp"[^>]*>`).FindString(h)
	class := regexp.MustCompile(`\bclass="([^"]*)"`).FindStringSubmatch(img)
	if len(class) < 2 {
		t.Fatalf("%s: header does not show the operator dark logo: %s", page, h)
	}
	tokens := map[string]bool{}
	for _, token := range strings.Fields(class[1]) {
		tokens[token] = true
	}
	// max-w-full and object-contain keep a wide wordmark inside the header
	// without distorting it.
	for _, want := range []string{"hidden", "dark:block", "h-8", "w-auto", "max-w-full", "object-contain"} {
		if !tokens[want] {
			t.Errorf("%s: operator dark logo lacks class %s: %s", page, want, img)
		}
	}
	for token := range tokens {
		for _, stock := range []string{"h-24", "h-28", "h-32", "h-48"} {
			if strings.HasSuffix(token, stock) {
				t.Errorf("%s: operator dark logo keeps the stock logo box (%s): %s", page, token, img)
			}
		}
	}
}

// Under the preset every icon is a Material Symbol (viewBox 0 -960 960 960,
// filled); the default look keeps the heroicons. GitHubIcon is a brand mark
// and is the same in both.
func TestTheme_IconSetFollowsThePreset(t *testing.T) {
	const symbolBox = `viewBox="0 -960 960 960"`
	const heroOutline = `stroke-width="1.5"`
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if strings.Contains(html, symbolBox) {
			t.Errorf("%s: default theme renders a Material Symbol", name)
		}
		if !strings.Contains(html, heroOutline) {
			t.Errorf("%s: default theme lost its heroicons", name)
		}
	}
	for name, html := range renderAllPages(t, lufoxBranding(t, true)) {
		if strings.Contains(html, heroOutline) || strings.Contains(html, `viewBox="0 0 20 20"`) {
			t.Errorf("%s: Lufox preset still renders a heroicon", name)
		}
		if !strings.Contains(html, symbolBox) {
			t.Errorf("%s: Lufox preset renders no Material Symbol", name)
		}
	}
}

// Every icon block has a Material Symbols counterpart, so no heroicon can
// survive under the preset when an icon is added to icons.html.
func TestTheme_EveryIconHasASymbol(t *testing.T) {
	define := regexp.MustCompile(`\{\{ define "([A-Za-z0-9]+)" \}\}`)
	names := func(src string) map[string]bool {
		set := map[string]bool{}
		for _, m := range define.FindAllStringSubmatch(src, -1) {
			set[m[1]] = true
		}

		return set
	}
	symbols := names(rawIconsLufox)
	for icon := range names(rawIcons) {
		if icon == "GitHubIcon" {
			continue
		}
		if !symbols[icon] {
			t.Errorf("icons-lufox.html lacks %s", icon)
		}
	}
	if symbols["GitHubIcon"] {
		t.Error("GitHubIcon is a brand mark and must not be replaced")
	}
}
