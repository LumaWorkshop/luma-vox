package setup

import _ "embed"

// The Vox app's icon, built from the layered icon by scripts/build-icon:
// appCatalog, an asset catalog macOS 26 and later show unframed, named
// appIconName, and appIcon, the same icon as a .icns for older macOS.
// Changing them needs a new AppVersion.
var (
	//go:embed icon/Assets.car
	appCatalog []byte
	//go:embed icon/vox.icns
	appIcon []byte
)

const appIconName = "luma-vox"
