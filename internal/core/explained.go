package core

// ExplainedError is a switch that didn't end as asked, in words for a person: what is
// true now, why, and what to do. It wraps one of the package's sentinel errors,
// which decides the exit code.
type ExplainedError struct {
	What string // the heading: what is wrong, or what is now true
	Why  string // optional detail
	Next string // optional closing advice, in prose
	Err  error  // the sentinel this is an instance of
}

func (p *ExplainedError) Error() string { return p.What }

// Unwrap returns the sentinel, so errors.Is(p, ErrNotSetUp) works.
func (p *ExplainedError) Unwrap() error { return p.Err }
