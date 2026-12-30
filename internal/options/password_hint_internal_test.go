package options

import "testing"

// ParseArgs gives no hint when PASSWORD_HINT is unset, empty or blank, and
// takes a set value with its surrounding whitespace trimmed.
func TestParseArgs_PasswordHint(t *testing.T) {
	tests := []struct {
		name string
		env  *string
		want string
	}{
		{name: "unset", env: nil, want: ""},
		{name: "empty", env: ptr(""), want: ""},
		{name: "blank", env: ptr("   "), want: ""},
		{name: "value with spaces", env: ptr(" Four or more words. "), want: "Four or more words."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := parseWithEnv(t, "PASSWORD_HINT", tt.env)
			if opts.PasswordHint != tt.want {
				t.Errorf("PasswordHint = %q, want %q", opts.PasswordHint, tt.want)
			}
		})
	}
}
