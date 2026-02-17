package port

import "errors"

// Domain errors for port validation.
var (
	ErrInvalidCoordinates = errors.New("invalid coordinates: latitude and longitude must be non-zero")
	ErrInvalidRadius      = errors.New("invalid radius: must be greater than zero")
)
