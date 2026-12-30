package options

import (
	"os"
	"testing"
)

func TestOpts_UsernameHints(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		example       string
		wantUsername  string
		wantOrAddress string
	}{
		{
			name:          "no example by default",
			example:       "",
			wantUsername:  "Your network username.",
			wantOrAddress: "Your email address, or your network username.",
		},
		{
			name:          "a configured example is shown",
			example:       "jdoe42",
			wantUsername:  "Your network username, for example jdoe42.",
			wantOrAddress: "Your email address, or your network username, for example jdoe42.",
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

// ParseArgs gives no example when BRANDING_USERNAME_EXAMPLE is unset, empty or
// blank, and shows a set value with its surrounding whitespace trimmed.
func TestParseArgs_UsernameExample(t *testing.T) {
	tests := []struct {
		name     string
		env      *string
		wantHint string
	}{
		{name: "unset", env: nil, wantHint: "Your network username."},
		{name: "empty", env: ptr(""), wantHint: "Your network username."},
		{name: "blank", env: ptr("   "), wantHint: "Your network username."},
		{name: "value with spaces", env: ptr(" jdoe42 "), wantHint: "Your network username, for example jdoe42."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := parseWithEnv(t, "BRANDING_USERNAME_EXAMPLE", tt.env)
			if got := opts.UsernameHint(); got != tt.wantHint {
				t.Errorf("UsernameHint() = %q, want %q", got, tt.wantHint)
			}
		})
	}
}

func ptr(s string) *string { return &s }

// parseWithEnv runs ParseArgs with the required settings and with the variable
// name set to value, or unset when value is nil.
func parseWithEnv(t *testing.T, name string, value *string) *Opts {
	t.Helper()

	t.Setenv("LDAP_SERVER", "ldaps://ldap.example.com:636")
	t.Setenv("LDAP_BASE_DN", "dc=example,dc=com")
	t.Setenv("LDAP_READONLY_USER", "cn=readonly,dc=example,dc=com")
	t.Setenv("LDAP_READONLY_PASSWORD", "secret")
	// t.Setenv restores the caller's value afterwards; the unset case
	// then removes the variable, so an exported value cannot leak in.
	t.Setenv(name, "")
	if value == nil {
		if err := os.Unsetenv(name); err != nil {
			t.Fatal(err)
		}
	} else {
		t.Setenv(name, *value)
	}

	opts, err := ParseArgs(nil)
	if err != nil {
		t.Fatalf("ParseArgs: %v", err)
	}

	return opts
}
