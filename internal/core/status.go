package core

// Status is the one vocabulary Vox reports every part's state in (ADR-0009).
type Status string

// The values a Status can take. Asleep applies only to what can sleep: Vox
// itself and the command recognizer.
const (
	StatusOn      Status = "on"
	StatusAsleep  Status = "asleep"
	StatusOff     Status = "off"
	StatusUnknown Status = "unknown"
)
