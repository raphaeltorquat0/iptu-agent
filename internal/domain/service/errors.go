package service

import "errors"

// Business logic constants.
const (
	MaxSearchRadiusMeters = 1000
	MinCompareProperties  = 2
	MaxCompareProperties  = 5
)

// Service errors.
var (
	ErrEmptyInscricao    = errors.New("inscription number is required")
	ErrEmptySearchQuery  = errors.New("at least street or neighborhood is required")
	ErrEmptyNeighborhood = errors.New("neighborhood is required")
	ErrTooFewProperties  = errors.New("at least 2 properties required for comparison")
	ErrTooManyProperties = errors.New("maximum 5 properties per comparison")
	ErrInsufficientData  = errors.New("insufficient data for comparison")
)
