//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// newPasswordPages renders the two pages that take a new password.
func newPasswordPages(t *testing.T, hint string) map[string]string {
	t.Helper()

	opts := &options.Opts{Branding: options.DefaultBranding(), PasswordHint: hint}

	index, err := RenderIndex(opts)
	if err != nil {
		t.Fatalf("render index: %v", err)
	}
	reset, err := RenderResetPassword(opts)
	if err != nil {
		t.Fatalf("render reset-password: %v", err)
	}

	return map[string]string{"index": string(index), "reset-password": string(reset)}
}

func byID(t *testing.T, page, id string) []*html.Node {
	t.Helper()

	return elementsWhere(t, page, func(n *html.Node) bool { return attrValue(n, "id") == id })
}

// The hint from PASSWORD_HINT stands at the field for the new password on both
// pages, escaped, and a screen reader reads it with the field.
func TestPasswordHintStandsAtTheNewPassword(t *testing.T) {
	t.Parallel()

	const hint = "Four or more <b>words</b>, for example Apple-river-table-cloud."

	for name, page := range newPasswordPages(t, hint) {
		hints := byID(t, page, "help-new_password")
		if len(hints) != 1 {
			t.Fatalf("%s: found %d hints at the new password, want 1", name, len(hints))
		}
		if text := hints[0].FirstChild; text == nil || text.Type != html.TextNode || text.Data != hint {
			t.Errorf("%s: the hint is not the configured text", name)
		}
		if !classTokens(hints[0])["wrap-anywhere"] {
			t.Errorf("%s: the hint must wrap anywhere, or a long example overflows the card", name)
		}

		inputs := byID(t, page, "input-new_password")
		if len(inputs) != 1 {
			t.Fatalf("%s: found %d inputs for the new password", name, len(inputs))
		}
		if described := strings.Fields(attrValue(inputs[0], "aria-describedby")); len(described) == 0 ||
			described[0] != "help-new_password" {
			t.Errorf("%s: aria-describedby = %q, want the hint first", name, described)
		}

		if len(byID(t, page, "help-confirm_password")) != 0 {
			t.Errorf("%s: the hint also stands at the confirmation", name)
		}
	}
}

func TestNoPasswordHintByDefault(t *testing.T) {
	t.Parallel()

	for name, page := range newPasswordPages(t, "") {
		if got := len(byID(t, page, "help-new_password")); got != 0 {
			t.Errorf("%s: found %d hints without PASSWORD_HINT", name, got)
		}
	}
}
