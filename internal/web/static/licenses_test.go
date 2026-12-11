package static_test

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/netresearch/ldap-selfservice-password-changer/internal/web/static"
)

// The binary and the image redistribute third-party fonts and icon path data,
// so their license texts must be embedded with them.
func TestStatic_EmbedsTheThirdPartyLicenses(t *testing.T) {
	licenses := map[string]string{
		"fonts/OFL-Manrope.txt":              "SIL OPEN FONT LICENSE Version 1.1",
		"fonts/OFL-IBM-Plex-Sans.txt":        "SIL OPEN FONT LICENSE Version 1.1",
		"lufox/LICENSE-Material-Symbols.txt": "Apache License",
		"companion/vendor/THREE-LICENSE.txt": "MIT",
	}
	for name, marker := range licenses {
		data, err := fs.ReadFile(static.Static, name)
		if err != nil {
			t.Errorf("%s is not embedded: %v", name, err)

			continue
		}
		if !strings.Contains(strings.ToUpper(string(data)), strings.ToUpper(marker)) {
			t.Errorf("%s does not contain %q", name, marker)
		}
	}
}
