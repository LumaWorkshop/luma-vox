// Package platform is the single place Vox is allowed to ask which operating
// system it is running on.
//
// Every OS check in Vox goes through this package. No other package may branch
// on runtime.GOOS. Connectors receive a Platform value and decide what to do with
// it; core receives one and treats it as opaque data.
//
// An unsupported OS is reported clearly rather than being made to look like a
// degraded supported one.
package platform
