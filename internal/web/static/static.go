// Package static embeds static web assets (CSS, JS, images) for the application.
package static

import "embed"

// Static embeds all static web assets including CSS, JavaScript, images, and manifest files.
// The license texts of the bundled fonts and Material Symbols travel with
// them, so the binary and the image carry them and /static/ serves them.
//
//go:embed *.css js/*.js *.png *.ico *.svg *.webp browserconfig.xml companion fonts/*.woff2 fonts/*.txt lufox/*.svg lufox/*.txt
var Static embed.FS
