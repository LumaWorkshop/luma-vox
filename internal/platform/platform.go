package platform

import "runtime"

// Platform is an operating system Vox may run on.
type Platform string

// The platforms Vox knows. Only MacOS is supported so far.
const (
	MacOS   Platform = "macOS"
	Linux   Platform = "Linux"
	Windows Platform = "Windows"
)

// Current is the platform Vox is running on, or its Go name if Vox doesn't
// know it.
func Current() Platform {
	switch runtime.GOOS {
	case "darwin":
		return MacOS
	case "linux":
		return Linux
	case "windows":
		return Windows
	default:
		return Platform(runtime.GOOS)
	}
}
