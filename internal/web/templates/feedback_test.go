//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"regexp"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// The forms validate in the page script and report through the error summary;
// without novalidate the browser's own bubble would show instead for an
// email-typed field, and the summary would stay hidden.
func TestFeedback_FormsDisableNativeValidation(t *testing.T) {
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if !strings.Contains(html, `id="form" method="post" novalidate`) {
			t.Errorf("%s: form must carry novalidate", name)
		}
	}
}

// The success message takes focus when the form is hidden, so it must be
// focusable by script.
func TestFeedback_SuccessMessageIsFocusable(t *testing.T) {
	re := regexp.MustCompile(`data-purpose="successContainer"[^>]*tabindex="-1"`)
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		if !re.MatchString(html) {
			t.Errorf("%s: success container must have tabindex=-1", name)
		}
	}
}

// Instructions and navigation that no longer apply after success are marked
// for the page script to hide.
func TestFeedback_StaleControlsAreHiddenOnSuccess(t *testing.T) {
	pages := renderAllPages(t, options.DefaultBranding())

	forgotButton := regexp.MustCompile(`(?s)<div[^>]*data-hide-on-success>\s*<a\s+href="/forgot-password"`)
	if !forgotButton.MatchString(pages["index"]) {
		t.Error("index: the Forgot Password button must hide on success")
	}
	for _, name := range []string{"forgot-password", "reset-password"} {
		if !regexp.MustCompile(`<p[^>]*data-hide-on-success`).MatchString(pages[name]) {
			t.Errorf("%s: the subtitle must hide on success", name)
		}
	}
}

// The start page is a change-password form, not a login: buttons say where
// they lead, and the reset page offers a new link instead of a form that asks
// for the forgotten password.
func TestFeedback_NavigationNamesItsTarget(t *testing.T) {
	pages := renderAllPages(t, options.DefaultBranding())

	for name, html := range pages {
		if strings.Contains(html, "Back to Login") || strings.Contains(html, "can now login") {
			t.Errorf("%s: still refers to a login page", name)
		}
	}
	if !strings.Contains(pages["forgot-password"], "Back to Change Password") {
		t.Error("forgot-password: back button should name the change-password page")
	}
	reset := pages["reset-password"]
	if !regexp.MustCompile(`(?s)href="/forgot-password".{0,1000}Request a New Reset Link`).MatchString(reset) {
		t.Error("reset-password: should link to /forgot-password to request a new link")
	}
	if !strings.Contains(reset, "sign in with your new password") {
		t.Error("reset-password: success text should say how to continue")
	}
}
