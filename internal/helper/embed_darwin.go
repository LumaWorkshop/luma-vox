//go:build darwin

package helper

import _ "embed"

// binary is vox-helper for macOS, built by scripts/build-helper.
//
//go:embed macos/vox-helper
var binary []byte
