//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"os"
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// hintPages renders every field whose hint names the username format: the
// change-password page, and the forgot-password page in username and in both
// mode. The key names the page and the id of its hint paragraph.
func hintPages(t *testing.T, opts *options.Opts) map[string]string {
	t.Helper()

	pages := map[string]string{}

	raw, err := RenderIndex(opts)
	if err != nil {
		t.Fatalf("render index: %v", err)
	}
	pages["index help-username"] = string(raw)

	for _, mode := range []options.ResetIdentifierMode{options.ResetIdentifierUsername, options.ResetIdentifierBoth} {
		withMode := *opts
		withMode.ResetIdentifierMode = mode

		raw, err := RenderForgotPassword(&withMode)
		if err != nil {
			t.Fatalf("render forgot-password (%s): %v", mode, err)
		}
		pages["forgot-password ("+string(mode)+") help-email"] = string(raw)
	}

	return pages
}

// hintText returns the text of the hint paragraph named in key.
func hintText(t *testing.T, key, page string) string {
	t.Helper()

	id := key[strings.LastIndex(key, " ")+1:]
	start := strings.Index(page, `<p id="`+id+`"`)
	if start < 0 {
		t.Fatalf("%s: no hint paragraph %q", key, id)
	}
	open := strings.Index(page[start:], ">")
	end := strings.Index(page[start:], "</p>")

	return page[start+open+1 : start+end]
}

// The username example in the hints comes from BRANDING_USERNAME_EXAMPLE
// (#757): unset keeps the stock example, a value replaces it, and an empty
// value drops the example while the hint itself stays.
func TestUsernameHintFollowsTheConfiguredExample(t *testing.T) {
	tests := []struct {
		name     string
		env      *string
		wantText map[string]string
	}{
		{
			name: "unset keeps the stock example",
			env:  nil,
			wantText: map[string]string{
				"username": "Your network username, for example firstname.lastname.",
				"both":     "Your email address, or your network username, for example firstname.lastname.",
			},
		},
		{
			name: "a value replaces the example",
			env:  ptr("jdoe42"),
			wantText: map[string]string{
				"username": "Your network username, for example jdoe42.",
				"both":     "Your email address, or your network username, for example jdoe42.",
			},
		},
		{
			name: "surrounding whitespace is ignored",
			env:  ptr("  jdoe42 "),
			wantText: map[string]string{
				"username": "Your network username, for example jdoe42.",
				"both":     "Your email address, or your network username, for example jdoe42.",
			},
		},
		{
			name: "an empty value drops the example",
			env:  ptr(""),
			wantText: map[string]string{
				"username": "Your network username.",
				"both":     "Your email address, or your network username.",
			},
		},
		{
			name: "markup in the value is escaped",
			env:  ptr(`<b>"x"</b>`),
			wantText: map[string]string{
				"username": "Your network username, for example &lt;b&gt;&#34;x&#34;&lt;/b&gt;.",
				"both":     "Your email address, or your network username, for example &lt;b&gt;&#34;x&#34;&lt;/b&gt;.",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LDAP_SERVER", "ldaps://ldap.example.com:636")
			t.Setenv("LDAP_BASE_DN", "dc=example,dc=com")
			t.Setenv("LDAP_READONLY_USER", "cn=readonly,dc=example,dc=com")
			t.Setenv("LDAP_READONLY_PASSWORD", "secret")
			// t.Setenv restores the caller's value afterwards; the unset case
			// then removes the variable, so an exported value cannot leak in.
			t.Setenv("BRANDING_USERNAME_EXAMPLE", "")
			if tt.env == nil {
				if err := os.Unsetenv("BRANDING_USERNAME_EXAMPLE"); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Setenv("BRANDING_USERNAME_EXAMPLE", *tt.env)
			}

			opts, err := options.ParseArgs(nil)
			if err != nil {
				t.Fatalf("ParseArgs: %v", err)
			}

			for key, page := range hintPages(t, opts) {
				want := tt.wantText["username"]
				if strings.Contains(key, "(both)") {
					want = tt.wantText["both"]
				}
				if got := hintText(t, key, page); got != want {
					t.Errorf("%s: hint = %q, want %q", key, got, want)
				}
			}
		})
	}
}

// An operator can set an example with no break opportunity, such as a user
// principal name. Without wrap-anywhere such a hint widens the card past a
// 320px viewport (measured: 360px in Chrome), which breaks reflow (WCAG
// 1.4.10).
func TestUsernameHintWrapsALongExample(t *testing.T) {
	example := "firstname.middlename.lastname@corp.example.internal"

	for key, page := range hintPages(t, &options.Opts{Branding: options.DefaultBranding(), UsernameExample: &example}) {
		id := key[strings.LastIndex(key, " ")+1:]
		hints := elementsWhere(t, page, func(n *html.Node) bool { return n.Data == "p" && attrValue(n, "id") == id })
		if len(hints) != 1 {
			t.Fatalf("%s: found %d hint paragraphs", key, len(hints))
		}
		if !classTokens(hints[0])["wrap-anywhere"] {
			t.Errorf("%s: the hint must wrap anywhere, or a long example overflows the card", key)
		}
	}
}

func ptr(s string) *string { return &s }
