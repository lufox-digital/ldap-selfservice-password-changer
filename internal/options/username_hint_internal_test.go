package options

import (
	"os"
	"testing"
)

func TestOpts_UsernameHints(t *testing.T) {
	t.Parallel()

	empty, custom := "", "jdoe42"
	tests := []struct {
		name          string
		example       *string
		wantUsername  string
		wantOrAddress string
	}{
		{
			name:          "an Opts assembled by hand gives the stock example",
			example:       nil,
			wantUsername:  "Your network username, for example firstname.lastname.",
			wantOrAddress: "Your email address, or your network username, for example firstname.lastname.",
		},
		{
			name:          "a configured example replaces it",
			example:       &custom,
			wantUsername:  "Your network username, for example jdoe42.",
			wantOrAddress: "Your email address, or your network username, for example jdoe42.",
		},
		{
			name:          "an empty example gives none",
			example:       &empty,
			wantUsername:  "Your network username.",
			wantOrAddress: "Your email address, or your network username.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			o := &Opts{UsernameExample: tt.example}
			if got := o.UsernameHint(); got != tt.wantUsername {
				t.Errorf("UsernameHint() = %q, want %q", got, tt.wantUsername)
			}
			if got := o.UsernameOrEmailHint(); got != tt.wantOrAddress {
				t.Errorf("UsernameOrEmailHint() = %q, want %q", got, tt.wantOrAddress)
			}
		})
	}
}

// ParseArgs keeps an empty BRANDING_USERNAME_EXAMPLE empty instead of
// restoring the default, trims the value, and stores the default when the
// variable is unset.
func TestParseArgs_UsernameExample(t *testing.T) {
	tests := []struct {
		name string
		env  *string
		want string
	}{
		{name: "unset", env: nil, want: DefaultUsernameExample},
		{name: "empty", env: new(string), want: ""},
		{name: "value with spaces", env: func() *string { s := " jdoe42 "; return &s }(), want: "jdoe42"},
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

			opts, err := ParseArgs(nil)
			if err != nil {
				t.Fatalf("ParseArgs: %v", err)
			}
			if opts.UsernameExample == nil {
				t.Fatal("UsernameExample is nil, want the resolved value")
			}
			if *opts.UsernameExample != tt.want {
				t.Errorf("UsernameExample = %q, want %q", *opts.UsernameExample, tt.want)
			}
		})
	}
}
