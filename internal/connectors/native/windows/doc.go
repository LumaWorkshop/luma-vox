// Package windows adapts Windows Voice Access.
//
// All Windows-specific implementation stays inside this package. Preference
// order for the control mechanism: documented Windows APIs, then PowerShell and
// system interfaces, then accessibility APIs, and only then UI automation.
//
// Status: unimplemented and unverified. No Windows machine has been available.
// It must report its state honestly rather than claiming parity with macOS.
package windows
