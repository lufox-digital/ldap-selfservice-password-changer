//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"regexp"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// The primary button's label must stay in the accessibility tree while a
// request is in flight: display:none would leave the busy button unnamed
// (WCAG 4.1.2). The spinner is decoration and must not become its name.
func TestA11y_PrimaryButtonKeepsItsNameWhileLoading(t *testing.T) {
	spinner := regexp.MustCompile(`<svg[^>]*animate-spin[^>]*aria-hidden="true"`)

	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if !strings.Contains(html, "[&[data-loading='true']>span]:sr-only") {
			t.Errorf("%s: the loading state must hide the label visually only (sr-only)", name)
		}
		if strings.Contains(html, "[&[data-loading='true']>span]:hidden") {
			t.Errorf("%s: the loading state removes the label from the accessibility tree", name)
		}
		if !spinner.MatchString(html) {
			t.Errorf("%s: the loading spinner must be aria-hidden", name)
		}
	}
}

// White on the dark-mode blue-500 measured 3.76:1 (WCAG 1.4.3 needs 4.5:1).
// The button keeps one background in both modes; blue-800 also meets the
// repository's 7:1 target.
func TestA11y_PrimaryButtonBackgroundIsTheSameInDarkMode(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if strings.Contains(html, "dark:bg-blue-500") {
			t.Errorf("%s: dark mode must not lighten the primary button", name)
		}
		if !strings.Contains(html, "bg-blue-800") {
			t.Errorf("%s: primary button should use bg-blue-800", name)
		}
	}
}

// An empty input is recognizable only by its border, so the border needs 3:1
// against the card (WCAG 1.4.11); gray-300 measured 1.47:1.
func TestA11y_InputBorderIsVisible(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if strings.Contains(html, "border-gray-300 bg-white") {
			t.Errorf("%s: input border still uses gray-300", name)
		}
		if !strings.Contains(html, "border-2 border-gray-500 bg-white") {
			t.Errorf("%s: input border should use gray-500", name)
		}
	}
}

// Hints are shown permanently and referenced by aria-describedby; there is no
// toggle button, and no placeholder repeats the visible label.
func TestA11y_HintsAreVisibleAndLinked(t *testing.T) {
	pages := renderAllPages(t, options.DefaultBranding())

	index := pages["index"]
	if !strings.Contains(index, `<p id="help-username"`) {
		t.Error("index: the username hint must be rendered as visible text")
	}
	if !strings.Contains(index, "for example firstname.lastname") {
		t.Error("index: the username hint must name the expected format")
	}
	if !strings.Contains(index, `aria-describedby="help-username errors-username"`) {
		t.Error("index: the username input must reference its hint")
	}

	for name, html := range pages {
		if strings.Contains(html, `data-purpose="help"`) {
			t.Errorf("%s: help toggle buttons should be gone", name)
		}
		if strings.Contains(html, "placeholder=") {
			t.Errorf("%s: inputs should not carry a placeholder that repeats the label", name)
		}
		if strings.Contains(html, "compact:text-[11px]") || strings.Contains(html, "font-semibold text-gray-900 uppercase") {
			t.Errorf("%s: field labels should be 14px and not uppercase", name)
		}
	}
}

// A text input's intrinsic width is about 20 characters, and the card takes
// its width from its content. Without w-full and min-w-0 the password rows
// push the card past a 320px viewport in comfortable mode (WCAG 1.4.10).
func TestA11y_InputRowCanShrink(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if !strings.Contains(html, `class="w-full min-w-0 flex-1 bg-transparent`) {
			t.Errorf("%s: the input must be allowed to shrink (min-w-0)", name)
		}
		if !strings.Contains(html, "compact:h-9 min-w-0 flex-1") {
			t.Errorf("%s: the input container must be allowed to shrink (min-w-0)", name)
		}
	}
}
