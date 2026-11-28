package usecase

import "errors"

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrUserNotFound         = errors.New("user not found")
	ErrUsernameTaken        = errors.New("user name already taken")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrPasswordAlreadySet   = errors.New("password already configured")
)

// ValidationError reports an invalid application input without an HTTP dependency.
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}
