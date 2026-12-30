package options

import "testing"

// PASSWORD_HINT and PAGE_NOTICE are texts of the operator. ParseArgs gives none
// when the variable is unset, empty or blank, and takes a set value with its
// surrounding whitespace trimmed. No text ends up in the other setting.
func TestParseArgs_OperatorTexts(t *testing.T) {
	settings := []struct {
		variable string
		text     func(*Opts) string
		other    func(*Opts) string
	}{
		{
			variable: "PASSWORD_HINT",
			text:     func(o *Opts) string { return o.PasswordHint },
			other:    func(o *Opts) string { return o.PageNotice },
		},
		{
			variable: "PAGE_NOTICE",
			text:     func(o *Opts) string { return o.PageNotice },
			other:    func(o *Opts) string { return o.PasswordHint },
		},
	}
	values := []struct {
		name string
		env  *string
		want string
	}{
		{name: "unset", env: nil, want: ""},
		{name: "empty", env: ptr(""), want: ""},
		{name: "blank", env: ptr("   "), want: ""},
		{name: "value with spaces", env: ptr(" Four or more words. "), want: "Four or more words."},
	}

	for _, setting := range settings {
		for _, value := range values {
			t.Run(setting.variable+" "+value.name, func(t *testing.T) {
				opts := parseWithEnv(t, setting.variable, value.env)
				if got := setting.text(opts); got != value.want {
					t.Errorf("text = %q, want %q", got, value.want)
				}
				if got := setting.other(opts); got != "" {
					t.Errorf("the other setting holds %q, want none", got)
				}
			})
		}
	}
}
