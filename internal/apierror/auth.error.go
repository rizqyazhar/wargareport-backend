package apierror

import "errors"

var ErrDuplicate = errors.New("username already used")
var ErrFailedRegister = errors.New("register failed")
