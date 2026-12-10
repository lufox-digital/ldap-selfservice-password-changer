package static

import "os"

// LightLogo is the name of the logo a branding directory supplies for light
// mode, and the file whose presence replaces a theme preset's logo.
const LightLogo = lightLogo

// Supplies reports whether the branding directory dir provides a servable
// override for name. It applies the checks of ValidateOverlay, so a file that
// would not be served does not count. An empty dir supplies nothing.
func Supplies(dir, name string) bool {
	if dir == "" {
		return false
	}
	if _, ok := overridableAssets[name]; !ok {
		return false
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer func() { _ = root.Close() }() //nolint:errcheck // read-only probe

	return checkOverride(root, name) == nil
}
