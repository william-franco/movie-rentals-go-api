package application

import "errors"

var (
	ErrForbidden         = errors.New("forbidden")
	ErrFineNotConfigured = errors.New("fine not configured")
)