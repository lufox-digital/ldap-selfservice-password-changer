//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"html"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
	"github.com/netresearch/ldap-selfservice-password-changer/internal/rpchandler"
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

// The success container takes focus, so it is not also a live region (that
// would announce the text twice), and the focus must be visible.
func TestFeedback_SuccessMessageFocusIsVisibleAndAnnouncedOnce(t *testing.T) {
	tag := regexp.MustCompile(`<div[^>]*data-purpose="successContainer"[^>]*>`)
	class := regexp.MustCompile(`class="([^"]*)"`)
	for name, html := range renderAllPages(t, options.DefaultBranding()) {
		open := tag.FindString(html)
		if open == "" {
			t.Fatalf("%s: no success container", name)
		}
		if strings.Contains(open, "aria-live") || strings.Contains(open, `role="status"`) {
			t.Errorf("%s: focused success container must not be a live region: %s", name, open)
		}
		m := class.FindStringSubmatch(open)
		if len(m) < 2 || !slices.Contains(strings.Fields(m[1]), "focus:ring-2") {
			t.Errorf("%s: success container needs a visible focus ring: %s", name, open)
		}
		// A focused div without a name announces nothing: the container is a
		// group named by the message paragraph.
		if !strings.Contains(open, `role="group"`) ||
			!strings.Contains(open, `aria-labelledby="success-message-text"`) ||
			!regexp.MustCompile(`<p id="success-message-text"[^>]*>[^<]+</p>`).MatchString(html) {
			t.Errorf("%s: success container must be a group named by its message: %s", name, open)
		}
	}
}

// After a reset the page offers the next step: a link to the change-password
// page, hidden until the success state shows it.
func TestFeedback_ResetSuccessLinksToChangePassword(t *testing.T) {
	reset := renderAllPages(t, options.DefaultBranding())["reset-password"]
	re := regexp.MustCompile(`(?s)<div class="([^"]*)" data-show-on-success>\s*<a\s+href="/"`)
	m := re.FindStringSubmatch(reset)
	if m == nil {
		t.Fatal("reset-password: no link to / marked data-show-on-success")
	}
	if !slices.Contains(strings.Fields(m[1]), "hidden") {
		t.Errorf("reset-password: the link must start hidden, class=%q", m[1])
	}
}

// The reset page reads the server's texts from data attributes (a link
// without a token, a reset that left the account locked) and renders the
// success text from the server's constant, so the texts cannot drift apart.
func TestFeedback_ResetPageCarriesServerTexts(t *testing.T) {
	reset := renderAllPages(t, options.DefaultBranding())["reset-password"]
	for attr, want := range map[string]string{
		"data-invalid-link-message":     rpchandler.MsgInvalidResetLink,
		"data-reset-but-locked-message": rpchandler.MsgResetButLocked,
	} {
		m := regexp.MustCompile(attr + `="([^"]*)"`).FindStringSubmatch(reset)
		if len(m) < 2 {
			t.Errorf("reset-password: no %s attribute", attr)
			continue
		}
		if got := html.UnescapeString(m[1]); got != want {
			t.Errorf("%s = %q, want %q", attr, got, want)
		}
	}
	m := regexp.MustCompile(`<p id="success-message-text"[^>]*>([^<]+)</p>`).FindStringSubmatch(reset)
	if len(m) < 2 || html.UnescapeString(m[1]) != rpchandler.MsgPasswordReset {
		t.Errorf("reset-password: success text = %q, want %q", m, rpchandler.MsgPasswordReset)
	}
}

// A reset that left the account locked uses up the link, so the page carries
// the server's text outside the form (which the script hides), as a focusable
// group named by that text, hidden until the script shows it.
func TestFeedback_ResetLockedOutcomeReplacesForm(t *testing.T) {
	reset := renderAllPages(t, options.DefaultBranding())["reset-password"]
	end := strings.Index(reset, "</form>")
	if end < 0 {
		t.Fatal("reset-password: no form")
	}
	re := regexp.MustCompile(`(?s)<div\s+role="group"\s+aria-labelledby="reset-locked-text"\s+class="([^"]*)"\s+` +
		`data-purpose="lockedContainer"\s+tabindex="-1"\s*>\s*<p id="reset-locked-text"[^>]*>([^<]+)</p>`)
	m := re.FindStringSubmatch(reset[end:])
	if m == nil {
		t.Fatal("reset-password: no locked-account container after the form")
	}
	classes := strings.Fields(m[1])
	if !slices.Contains(classes, "hidden") || !slices.Contains(classes, "focus:ring-2") {
		t.Errorf("locked container must start hidden and show a focus ring, class=%q", m[1])
	}
	if got := html.UnescapeString(m[2]); got != rpchandler.MsgResetButLocked {
		t.Errorf("locked container text = %q, want %q", got, rpchandler.MsgResetButLocked)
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
