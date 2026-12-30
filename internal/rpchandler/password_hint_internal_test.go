package rpchandler

import (
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/options"
)

// Everybody can read the hint, so a password that stands in it is no secret.
func TestValidateNewPassword_RefusesAPasswordFromTheHint(t *testing.T) {
	t.Parallel()

	const hint = "Four or more words with hyphens and one capital letter, for example Apple-river-table-cloud."

	tests := []struct {
		name     string
		hint     string
		password string
		want     string
	}{
		{name: "the example", hint: hint, password: "Apple-river-table-cloud", want: msgTakenFromHint},
		{name: "the example in other case", hint: hint, password: "apple-River-table-cloud", want: msgTakenFromHint},
		{name: "a part of the example", hint: hint, password: "Apple-river-table", want: msgTakenFromHint},
		{
			name: "a letter with two lower-case forms",
			hint: "for example River-κόσμος", password: "River-ΚΌΣΜΟΣ", want: msgTakenFromHint,
		},
		{name: "own words", hint: hint, password: "Paper-window-green-boat", want: ""},
		{name: "the example with a change", hint: hint, password: "Apple-river-table-clouds", want: ""},
		{name: "no hint configured", hint: "", password: "Apple-river-table-cloud", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			opts := &options.Opts{MinLength: 8, MinSymbols: 1, MinUppercase: 1, MinLowercase: 1, PasswordHint: tt.hint}

			got := ""
			if err := ValidateNewPassword(tt.password, "alice", opts); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("ValidateNewPassword(%q) = %q, want %q", tt.password, got, tt.want)
			}
		})
	}
}
