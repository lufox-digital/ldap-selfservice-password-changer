//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"regexp"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// The footer link's accessible name must contain its visible text (WCAG 2.5.3),
// so speech-input users can say what they see. The simplest way to guarantee
// that is to have no aria-label at all.
func TestChrome_FooterLinkNameIsItsVisibleText(t *testing.T) {
	link := regexp.MustCompile(`(?s)<a\s[^>]*href="https://github\.com/[^"]*"[^>]*>`)
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		tag := link.FindString(html)
		if tag == "" {
			t.Fatalf("%s: no GitHub link in the footer", name)
		}
		if strings.Contains(tag, "aria-label") {
			t.Errorf("%s: GitHub link carries an aria-label that differs from its text: %s", name, tag)
		}
		if !strings.Contains(tag, "github.com/lufox-digital/ldap-selfservice-password-changer") {
			t.Errorf("%s: GitHub link should point at the lufox-digital repository: %s", name, tag)
		}
	}
}

// The display toolbar is the first thing on screen, top right, so it must be
// the first thing in the DOM too, or the tab order runs against the visual
// order (WCAG 2.4.3).
func TestChrome_ToolbarPrecedesTheHeader(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		toolbar := strings.Index(html, `role="toolbar"`)
		header := strings.Index(html, `<header`)
		if toolbar < 0 || header < 0 {
			t.Fatalf("%s: toolbar at %d, header at %d", name, toolbar, header)
		}
		if toolbar > header {
			t.Errorf("%s: toolbar comes after the header in the DOM", name)
		}
	}
}

// The animated keyholder is a button that screen readers announce, so it
// must be reachable with Tab too (WCAG 2.1.1). A negative tabindex on the host
// would take its shadow button out of the tab order. The toolbar test above
// keeps it from being the first tab stop.
func TestChrome_CompanionIsATabStop(t *testing.T) {
	html := renderAllPages(t, options.DefaultBranding())["index"]
	tag := regexp.MustCompile(`<login-companion[^>]*>`).FindString(html)
	if tag == "" {
		t.Fatal("start page should render the keyholder companion")
	}
	if strings.Contains(tag, "tabindex") {
		t.Errorf("companion must stay in the tab order: %s", tag)
	}
	label := regexp.MustCompile(`\blabel="([^"]*)"`).FindStringSubmatch(tag)
	if len(label) < 2 || label[1] == "" {
		t.Fatalf("companion should carry a label: %s", tag)
	}
}
