// Package logging writes Vox's operational log to the platform's standard
// location.
//
// Dictated text is never logged. Not at any level, not in any build. The one
// exception, which can be turned off, is the end of a dictation where a Vox
// phrase is: what was removed as a phrase, or, if a phrase ended dictation
// and nothing was, the last three words (ADR-0033). Otherwise what gets
// logged is operational only: requested Vox mode, detected state, connector
// operations, transition results, timeouts, errors, rollbacks, final state.
package logging
