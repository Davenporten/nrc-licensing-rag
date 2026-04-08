package domain

import "errors"

// Auth-related domain errors
var (
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrTokenInvalid    = errors.New("token invalid or expired")
	ErrJobNotFound     = errors.New("job not found")
	ErrNotImplemented  = errors.New("not implemented")
)
