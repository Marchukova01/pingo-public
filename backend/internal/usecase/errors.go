package usecase

import "errors"

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrUsernameTaken        = errors.New("user name already taken")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrPasswordAlreadySet   = errors.New("password already configured")
	ErrEmailUnavailable     = errors.New("email verification is not configured")
	ErrEmailAlreadyVerified = errors.New("email already verified")
	ErrEmailRateLimited     = errors.New("email verification request is too frequent")
	ErrEmailDelivery        = errors.New("verification email could not be sent")
	ErrInvalidEmailCode     = errors.New("invalid or expired verification code")
	ErrInvalidResetCode     = errors.New("invalid or expired password reset code")
)

// ValidationError reports an invalid application input without an HTTP dependency.
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}
