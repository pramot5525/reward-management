// Package errs defines the application errors shared by the core and the
// adapters. It is transport-agnostic apart from the suggested HTTP status.
package errs

import "net/http"

type AppError struct {
	Status  int // suggested HTTP status
	Code    int // stable application error code
	Message string
}

func (e *AppError) Error() string { return e.Message }

var (
	ErrFullyRedeemed        = &AppError{Status: http.StatusBadRequest, Code: 400001, Message: "fully redeemed"}
	ErrRewardExpired        = &AppError{Status: http.StatusBadRequest, Code: 400002, Message: "reward expired"}
	ErrFullyRedeemedForUser = &AppError{Status: http.StatusBadRequest, Code: 400003, Message: "fully redeemed for user"}
	ErrNoCodeRemaining      = &AppError{Status: http.StatusBadRequest, Code: 400004, Message: "no reward code remaining"}
	ErrRewardNotAvailable   = &AppError{Status: http.StatusBadRequest, Code: 400005, Message: "reward not available"}
	ErrNotEligible          = &AppError{Status: http.StatusForbidden, Code: 403001, Message: "user is not eligible for this reward"}
	ErrRewardNotFound       = &AppError{Status: http.StatusNotFound, Code: 404001, Message: "reward not found"}
	ErrRewardCodeNotFound   = &AppError{Status: http.StatusNotFound, Code: 404002, Message: "reward code not found"}
	ErrRewardCodeExists     = &AppError{Status: http.StatusConflict, Code: 409001, Message: "reward code already exists for this reward"}
	ErrRewardCodeRedeemed   = &AppError{Status: http.StatusConflict, Code: 409002, Message: "reward code has already been redeemed"}
)

// BadRequest builds a validation error with a caller-supplied message.
func BadRequest(message string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: 400000, Message: message}
}
