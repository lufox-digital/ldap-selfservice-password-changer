//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// belowHeading returns the paragraph that follows the h1 of a page.
func belowHeading(t *testing.T, page string) *html.Node {
	t.Helper()

	headings := elementsWhere(t, page, func(n *html.Node) bool { return n.Data == "h1" })
	if len(headings) != 1 {
		t.Fatalf("found %d h1 elements, want 1", len(headings))
	}
	for n := headings[0].NextSibling; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode {
			return n
		}
	}
	t.Fatal("nothing follows the h1")

	return nil
}

// The text from PAGE_NOTICE stands below the heading of the start page,
// escaped, and on no other page.
func TestPageNoticeStandsBelowTheHeadingOfTheStartPage(t *testing.T) {
	t.Parallel()

	const notice = "For <b>customer</b> accounts only."
	opts := &options.Opts{Branding: options.DefaultBranding(), PageNotice: notice}

	index, err := RenderIndex(opts)
	if err != nil {
		t.Fatalf("render index: %v", err)
	}
	paragraph := belowHeading(t, string(index))
	if got := strings.TrimSpace(textOf(paragraph)); paragraph.Data != "p" || got != notice {
		t.Errorf("below the heading stands <%s> %q, want <p> %q", paragraph.Data, got, notice)
	}
	if !classTokens(paragraph)["wrap-anywhere"] {
		t.Error("the notice must wrap anywhere, or a long address in it overflows the card")
	}

	reset, err := RenderResetPassword(opts)
	if err != nil {
		t.Fatalf("render reset-password: %v", err)
	}
	forgot, err := RenderForgotPassword(opts)
	if err != nil {
		t.Fatalf("render forgot-password: %v", err)
	}
	for name, page := range map[string][]byte{"reset-password": reset, "forgot-password": forgot} {
		if strings.Contains(string(page), "accounts only") {
			t.Errorf("%s: the notice of the start page stands here too", name)
		}
	}
}

func TestNoPageNoticeByDefault(t *testing.T) {
	t.Parallel()

	index, err := RenderIndex(&options.Opts{Branding: options.DefaultBranding()})
	if err != nil {
		t.Fatalf("render index: %v", err)
	}
	if got := belowHeading(t, string(index)); got.Data != "h2" {
		t.Errorf("below the heading stands <%s> %q without PAGE_NOTICE, want no paragraph", got.Data, textOf(got))
	}
}
