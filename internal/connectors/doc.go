// Package connectors holds Vox's side of each connector: the code that links
// Vox's core model to one voice system on one platform. The other side, where
// a voice system needs one, is its extension under extensions/.
//
// Connectors are grouped by the kind of voice system they drive:
//
//	command     command recognizers that run everywhere   (Talon)
//	native      each OS's native voice control            (Voice Control, Voice Access, ...)
//	dictation   dictation tools                           (Superwhisper, whisper.cpp, ...)
//
// Command recognizers, native voice control included, share the command axis:
// only one may be active at a time. Dictation tools are on the dictation axis,
// which is independent of it.
//
// All platform-specific and tool-specific knowledge lives below this package.
// A connector reports honestly what its voice system can and cannot do through
// its capabilities, rather than pretending at feature parity it does not have.
package connectors
