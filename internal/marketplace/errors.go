package marketplace

import "errors"

// Sentinel errors for marketplace domain logic.
var (
	ErrValidation        = errors.New("validation error")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrPartnerNotActive  = errors.New("partner is not active")
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
)
