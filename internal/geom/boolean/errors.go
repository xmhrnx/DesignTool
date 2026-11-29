package boolean

import "errors"

// Errors returned by Apply; they are wrapped with details.
var (
	// ErrUnknownOp reports an Op outside the defined constants.
	ErrUnknownOp = errors.New("boolean: unknown operation")
	// ErrUnknownFillRule reports a FillRule outside the defined constants.
	ErrUnknownFillRule = errors.New("boolean: unknown fill rule")
	// ErrNonFinite reports a NaN or infinite coordinate or tolerance.
	ErrNonFinite = errors.New("boolean: non-finite value")
)
