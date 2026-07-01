package errors

import "errors"

var (
	ErrInvalidCIDR    = errors.New("invalid cidr")
	ErrInvalidPorts   = errors.New("invalid ports")
	ErrMissingInput   = errors.New("missing input file")
	ErrUnsupportedOut = errors.New("unsupported output format")
	ErrFOFACredential = errors.New("missing fofa credentials")
)
