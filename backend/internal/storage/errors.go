package storage

import "errors"

var ErrUsernameTaken = errors.New("user name already taken")
var ErrPasswordAlreadySet = errors.New("password already configured")
