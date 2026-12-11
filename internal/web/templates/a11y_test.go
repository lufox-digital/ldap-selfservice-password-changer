//nolint:testpackage // consistent with templates_test.go
package templates

import (
	"strings"
	"testing"

	"golang.org/x/net/html"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// The primary button's label must stay in the accessibility tree while a
// request is in flight: display:none would leave the busy button unnamed
// (WCAG 4.1.2). The spinner is decoration and must not become its name.
func TestA11y_PrimaryButtonKeepsItsNameWhileLoading(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		buttons := elementsWhere(t, page, func(n *html.Node) bool {
			return n.Data == "button" && attrValue(n, "type") == "submit"
		})
		if len(buttons) != 1 {
			t.Fatalf("%s: want 1 submit button, found %d", name, len(buttons))
		}
		button := buttons[0]
		classes := classTokens(button)
		if !classes["[&[data-loading='true']>span]:sr-only"] {
			t.Errorf("%s: the loading state must hide the label visually only (sr-only)", name)
		}
		if classes["[&[data-loading='true']>span]:hidden"] {
			t.Errorf("%s: the loading state removes the label from the accessibility tree", name)
		}
		// The loading variants select direct children, so label and spinner
		// must be children of the button itself.
		labels := childrenWhere(button, func(n *html.Node) bool { return n.Data == "span" })
		if len(labels) != 1 || strings.TrimSpace(textOf(labels[0])) == "" {
			t.Errorf("%s: the submit button needs one <span> child holding its label", name)
		}
		spinners := childrenWhere(button, func(n *html.Node) bool {
			return n.Data == "svg" && classTokens(n)["animate-spin"]
		})
		if len(spinners) != 1 || attrValue(spinners[0], "aria-hidden") != "true" {
			t.Errorf("%s: the submit button needs one aria-hidden spinner <svg> child", name)
		}
	}
}

func childrenWhere(n *html.Node, match func(*html.Node) bool) []*html.Node {
	var found []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && match(c) {
			found = append(found, c)
		}
	}
	return found
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}

// White on the dark-mode blue-500 measured 3.76:1 (WCAG 1.4.3 needs 4.5:1).
// The button keeps one background in both modes; blue-800 also meets the
// repository's 7:1 target. On the dark card blue-800 is only 2.23:1, so the
// button's shape needs a lighter dark-mode border: blue-400 is 7.47:1
// against the dark card (WCAG 1.4.11 needs 3:1). A dark: background class may
// only repeat the light one (the Lufox theme test reads the dark steps).
func TestA11y_PrimaryButtonBackgroundIsTheSameInDarkMode(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		buttons := elementsWhere(t, page, func(n *html.Node) bool {
			return n.Data == "button" && attrValue(n, "type") == "submit"
		})
		if len(buttons) != 1 {
			t.Fatalf("%s: want 1 submit button, found %d", name, len(buttons))
		}
		classes := classTokens(buttons[0])
		if !classes["bg-blue-800"] {
			t.Errorf("%s: primary button should use bg-blue-800", name)
		}
		if !classes["dark:border-blue-400"] {
			t.Errorf("%s: primary button needs the dark-mode border dark:border-blue-400", name)
		}
		for token := range classes {
			isDarkBg := strings.HasPrefix(token, "dark:bg-") || strings.HasPrefix(token, "dark:hover:bg-")
			if isDarkBg && !classes[strings.TrimPrefix(token, "dark:")] {
				t.Errorf("%s: dark mode must not change the primary button background (%s)", name, token)
			}
		}
	}
}

// An empty input is recognizable only by its border (WCAG 1.4.11): the
// border needs 3:1 against the card; gray-300 measured 1.47:1.
func TestA11y_InputBorderIsVisible(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		containers := elementsWhere(t, page, func(n *html.Node) bool {
			return n.Data == "div" && attrValue(n, "data-purpose") == "inputContainer"
		})
		if len(containers) == 0 {
			t.Errorf("%s: no input container found", name)
		}
		for _, n := range containers {
			assertVisibleBorder(t, name+" input container", classTokens(n))
		}
	}
}

// An icon-only button is recognizable only by its border too, and its icon
// sits centered in the fixed-size box.
func TestA11y_IconButtonsAreVisibleAndCentered(t *testing.T) {
	wantButtons := map[string]int{"index": 3 + 2, "reset-password": 2 + 2, "forgot-password": 0 + 2}

	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		want, ok := wantButtons[name]
		if !ok {
			t.Fatalf("%s: no expected button count for this page", name)
		}
		buttons := elementsWhere(t, page, isIconButton)
		if len(buttons) != want {
			t.Errorf("%s: want %d reveal and toolbar buttons, found %d", name, want, len(buttons))
		}
		for _, n := range buttons {
			what := name + " button " + attrValue(n, "id") + attrValue(n, "data-purpose")
			assertVisibleBorder(t, what, classTokens(n))
			assertCentered(t, what, classTokens(n))
		}
	}
}

// Compact mode shrinks controls to 36px for fine pointers; on a touch screen
// buttons keep 44px and input boxes 48px, so the input inside them is 44px
// (WCAG 2.5.5), whatever the density.
func TestA11y_CompactKeeps44pxTargetsOnTouch(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		found := 0
		for _, n := range elementsWhere(t, page, func(n *html.Node) bool { return n.Type == html.ElementNode }) {
			found += assertTouchSizes(t, name, n)
		}
		if found == 0 {
			t.Fatalf("%s: no compact-sized controls found", name)
		}
	}
}

// assertTouchSizes checks that each compact size on n has its coarse-pointer
// partner and returns how many compact sizes n carries.
func assertTouchSizes(t *testing.T, page string, n *html.Node) int {
	t.Helper()
	sizes := map[string]string{
		"compact:h-9": "compact:any-pointer-coarse:h-11",
		"compact:w-9": "compact:any-pointer-coarse:w-11",
	}
	classes := classTokens(n)
	found := 0
	for small, touch := range sizes {
		if !classes[small] {
			continue
		}
		found++
		if small == "compact:h-9" && isInputContainer(n) {
			touch = "compact:any-pointer-coarse:h-12"
		}
		if !classes[touch] {
			t.Errorf("%s: <%s id=%q> has %s but no %s", page, n.Data, attrValue(n, "id"), small, touch)
		}
	}
	return found
}

// The focusable <input> sits inside its box's border, 2px wide or 3px under
// prefers-contrast: more. Where targets are 44px (comfortable mode, and compact
// mode with a coarse pointer) the box is 48px, or 50px with the thicker
// border, so the input itself is 44px tall (WCAG 2.5.5). Compact mode with a
// fine pointer keeps its 36px box.
func TestA11y_TextInputIs44pxTallWhereTargetsAre44px(t *testing.T) {
	want := []string{
		"comfortable:h-12", "compact:any-pointer-coarse:h-12", "compact:h-9",
		"contrast-more:comfortable:h-[50px]", "contrast-more:compact:any-pointer-coarse:h-[50px]",
	}
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		containers := elementsWhere(t, page, isInputContainer)
		if len(containers) == 0 {
			t.Fatalf("%s: no input container found", name)
		}
		for _, n := range containers {
			assertInputBoxHeights(t, name, classTokens(n), want)
		}
	}
}

func assertInputBoxHeights(t *testing.T, page string, classes map[string]bool, want []string) {
	t.Helper()
	for _, token := range want {
		if !classes[token] {
			t.Errorf("%s: input box needs %s so the input is 44px tall", page, token)
		}
	}
	if classes["comfortable:h-11"] || classes["compact:any-pointer-coarse:h-11"] {
		t.Errorf("%s: a 44px input box leaves the input 40px tall", page)
	}
}

func isIconButton(n *html.Node) bool {
	if n.Data != "button" {
		return false
	}
	id := attrValue(n, "id")
	return attrValue(n, "data-purpose") == "reveal" || id == "densityToggle" || id == "themeToggle"
}

func assertCentered(t *testing.T, what string, classes map[string]bool) {
	t.Helper()
	for _, token := range []string{"flex", "items-center", "justify-center"} {
		if !classes[token] {
			t.Errorf("%s: icon must be centered (missing %s)", what, token)
		}
	}
}

func assertVisibleBorder(t *testing.T, what string, classes map[string]bool) {
	t.Helper()
	for _, token := range []string{"border-2", "border-gray-500", "dark:border-gray-400"} {
		if !classes[token] {
			t.Errorf("%s: border should carry %s", what, token)
		}
	}
	if classes["border-gray-300"] {
		t.Errorf("%s: border still uses gray-300", what)
	}
}

// Comfortable mode promises 44x44px targets (WCAG 2.5.5) for buttons and
// bordered input boxes, the secondary link button included; its border is
// the same 3:1 outline as the other controls (WCAG 1.4.11).
func TestA11y_SecondaryButtonMeetsComfortableTargetSize(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		links := elementsWhere(t, page, func(n *html.Node) bool {
			return n.Data == "a" && classTokens(n)["bg-transparent"] && classTokens(n)["font-semibold"]
		})
		if len(links) == 0 {
			t.Fatalf("%s: no secondary button found", name)
		}
		for _, link := range links {
			classes := classTokens(link)
			assertVisibleBorder(t, name+" secondary button", classes)
			if !classes["comfortable:h-11"] {
				t.Errorf("%s: secondary button must be 44px high in comfortable mode (comfortable:h-11)", name)
			}
			if classes["comfortable:h-10"] {
				t.Errorf("%s: secondary button still 40px high in comfortable mode", name)
			}
		}
	}
}

// The password checklist is text the user must read; it stays 14px in both
// densities, like labels and error text.
func TestA11y_PolicyChecklistIs14px(t *testing.T) {
	pages := renderAllPages(t, options.DefaultBranding())
	for _, name := range []string{"index", "reset-password"} {
		page := pages[name]
		lists := elementsWhere(t, page, func(n *html.Node) bool { return attrValue(n, "id") == "password-policy" })
		if len(lists) != 1 {
			t.Fatalf("%s: want 1 password policy list, found %d", name, len(lists))
		}
		classes := classTokens(lists[0])
		if !classes["text-sm"] {
			t.Errorf("%s: policy checklist must use text-sm", name)
		}
		for token := range classes {
			if strings.Contains(token, "text-xs") {
				t.Errorf("%s: policy checklist must not shrink below 14px (%s)", name, token)
			}
		}
	}
}

// Error text, inline and below the submit button, is 14px in both densities.
func TestA11y_ErrorTextIs14px(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		containers := elementsWhere(t, page, func(n *html.Node) bool { return attrValue(n, "data-purpose") == "errors" })
		if len(containers) < 2 {
			t.Fatalf("%s: want field and submit error containers, found %d", name, len(containers))
		}
		for _, n := range containers {
			classes := classTokens(n)
			if !classes["text-sm"] {
				t.Errorf("%s: error container %q must use text-sm", name, attrValue(n, "id"))
			}
			for token := range classes {
				if strings.Contains(token, "text-xs") {
					t.Errorf("%s: error container %q must not shrink below 14px (%s)", name, attrValue(n, "id"), token)
				}
			}
		}
	}
}

// elementsWhere parses page and returns every element for which match is true.
// Class attributes contain ">" (arbitrary variants), so a regex over the tag
// text would cut them short.
func elementsWhere(t *testing.T, page string, match func(*html.Node) bool) []*html.Node {
	t.Helper()
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatalf("parse page: %v", err)
	}
	var found []*html.Node
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && match(n) {
			found = append(found, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return found
}

func attrValue(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func classTokens(n *html.Node) map[string]bool {
	tokens := map[string]bool{}
	for _, token := range strings.Fields(attrValue(n, "class")) {
		tokens[token] = true
	}
	return tokens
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

	for name, page := range pages {
		if strings.Contains(page, `data-purpose="help"`) {
			t.Errorf("%s: help toggle buttons should be gone", name)
		}
		if strings.Contains(page, "placeholder=") {
			t.Errorf("%s: inputs should not carry a placeholder that repeats the label", name)
		}
		labels := elementsWhere(t, page, func(n *html.Node) bool { return n.Data == "label" })
		if len(labels) == 0 {
			t.Fatalf("%s: no field labels found", name)
		}
		for _, label := range labels {
			assertLabelIs14px(t, name, label)
		}
	}
}

func assertLabelIs14px(t *testing.T, page string, label *html.Node) {
	t.Helper()
	classes := classTokens(label)
	if !classes["text-sm"] || classes["uppercase"] {
		t.Errorf("%s: field label %q should be 14px and not uppercase", page, attrValue(label, "for"))
	}
	for token := range classes {
		if strings.HasPrefix(token, "compact:text-") {
			t.Errorf("%s: field label %q must not shrink in compact mode (%s)", page, attrValue(label, "for"), token)
		}
	}
}

// The forgot-password field accepts a username in "username" and "both"
// mode, and then shows the same format hint as the change-password page.
func TestA11y_ForgotPasswordUsernameHint(t *testing.T) {
	for _, mode := range []options.ResetIdentifierMode{options.ResetIdentifierUsername, options.ResetIdentifierBoth} {
		raw, err := RenderForgotPassword(&options.Opts{Branding: options.DefaultBranding(), ResetIdentifierMode: mode})
		if err != nil {
			t.Fatalf("%s: render: %v", mode, err)
		}
		page := string(raw)
		if !strings.Contains(page, `<p id="help-email"`) || !strings.Contains(page, "for example firstname.lastname") {
			t.Errorf("%s: the username format hint must be rendered as visible text", mode)
		}
		if !strings.Contains(page, `aria-describedby="help-email errors-email"`) {
			t.Errorf("%s: the input must reference its hint", mode)
		}
	}
}

// A text input's intrinsic width is about 20 characters, and the card takes
// its width from its content. Without w-full and min-w-0 the password rows
// push the card past a 320px viewport in comfortable mode (WCAG 1.4.10).
func TestA11y_InputRowCanShrink(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		containers := elementsWhere(t, page, isInputContainer)
		if len(containers) == 0 {
			t.Fatalf("%s: no input containers found", name)
		}
		for _, container := range containers {
			if classes := classTokens(container); !classes["min-w-0"] || !classes["flex-1"] {
				t.Errorf("%s: the input container must be allowed to shrink (min-w-0 flex-1)", name)
			}
		}
		for _, input := range elementsWhere(t, page, isTextInput) {
			if classes := classTokens(input); !classes["w-full"] || !classes["min-w-0"] || !classes["flex-1"] {
				t.Errorf("%s: input %q must be allowed to shrink (w-full min-w-0 flex-1)", name, attrValue(input, "id"))
			}
		}
	}
}

// The input itself is the click and tap target, so it must fill the bordered
// container: vertical padding on the container would shrink it to one line
// of text inside a 44px (comfortable) or 36px (compact) box.
func TestA11y_InputFillsItsContainer(t *testing.T) {
	for name, page := range renderAllPages(t, options.DefaultBranding()) {
		for _, container := range elementsWhere(t, page, isInputContainer) {
			for token := range classTokens(container) {
				variant := token[strings.LastIndex(token, ":")+1:]
				if strings.HasPrefix(variant, "py-") || strings.HasPrefix(variant, "pt-") || strings.HasPrefix(variant, "pb-") {
					t.Errorf("%s: the input container must not pad the input vertically (%s)", name, token)
				}
			}
		}
	}
}

func isInputContainer(n *html.Node) bool { return attrValue(n, "data-purpose") == "inputContainer" }

func isTextInput(n *html.Node) bool {
	return n.Data == "input" && attrValue(n, "type") != "hidden" && attrValue(n, "type") != "checkbox"
}
